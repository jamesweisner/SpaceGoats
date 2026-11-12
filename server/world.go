package main

import (
	"encoding/json"
	"log"
	"math/rand/v2"
	"time"
)

const (
	worldRadius    = 25 // 51x51 rooms across.
	batchMaxEvents = 256
	batchMaxAge    = 100 * time.Millisecond
	eventQueueSize = 1024
	clientSendSize = 64
)

type Pos struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Client is one websocket connection. A player can have several (e.g. two
// tabs). The game thread sends to it without blocking; a writer goroutine
// forwards messages to the socket.
type Client struct {
	PlayerID string
	send     chan []byte
}

type EventKind int

const (
	EventJoin EventKind = iota
	EventLeave
	EventMove
)

type Event struct {
	Kind   EventKind
	Client *Client
	Dir    string // For EventMove: "n", "s", "e" or "w".
}

// roomMsg is what players may see of a room. Only cleared rooms are sent.
type roomMsg struct {
	X           int     `json:"x"`
	Y           int     `json:"y"`
	Temperature int     `json:"temperature"`
	Ore         float64 `json:"ore"`
}

// snapshotMsg is the full state a client needs, sent when it connects.
type snapshotMsg struct {
	Type    string         `json:"type"`
	You     string         `json:"you"`
	Radius  int            `json:"radius"`
	Players map[string]Pos `json:"players"` // Online players only.
	Rooms   []roomMsg      `json:"rooms"`   // Cleared rooms only.
}

// updateMsg is what changed in one batch, sent to clients that already have a snapshot.
type updateMsg struct {
	Type    string         `json:"type"`
	Players map[string]Pos `json:"players,omitempty"` // Players who moved or came online.
	Gone    []string       `json:"gone,omitempty"`    // Players who went offline.
	Rooms   []roomMsg      `json:"rooms,omitempty"`   // Rooms newly cleared.
}

// World owns all game state. Only the goroutine running Run touches it;
// everything else talks to it through the events channel.
type World struct {
	events chan Event
	store  *Store

	players map[string]Pos // Every player who has ever joined, online or not.
	rooms   map[Pos]*Room  // Every room in the world.
	clients map[*Client]bool
	online  map[string]int // Connected clients per player.

	// Changes made by the current batch.
	dirtyPlayers map[string]bool  // To save.
	changed      map[string]bool  // To broadcast: moved, came online or went offline.
	newlyCleared []Pos            // To save and broadcast.
	joined       map[*Client]bool // To send a snapshot.

	maxEvents int
	maxAge    time.Duration
}

// NewWorld loads the world from the store, generating it first if the store is empty.
func NewWorld(store *Store) (*World, error) {
	seed, rooms, ok, err := store.LoadWorld()
	if err != nil {
		return nil, err
	}
	if !ok {
		seed = rand.Uint64()
		rooms = generateRooms(seed)
		if err := store.CreateWorld(seed, rooms); err != nil {
			return nil, err
		}
		log.Printf("generated a new world from seed %d", seed)
	}
	players, err := store.LoadPlayers()
	if err != nil {
		return nil, err
	}
	return &World{
		events:       make(chan Event, eventQueueSize),
		store:        store,
		players:      players,
		rooms:        rooms,
		clients:      map[*Client]bool{},
		online:       map[string]int{},
		dirtyPlayers: map[string]bool{},
		changed:      map[string]bool{},
		joined:       map[*Client]bool{},
		maxEvents:    batchMaxEvents,
		maxAge:       batchMaxAge,
	}, nil
}

func (w *World) Run() {
	for {
		w.runBatch()
	}
}

// runBatch waits for one event, then keeps applying queued events until the
// queue is empty, the batch is full, or the batch is too old. It then saves
// the changes and sends the outbox. It returns the number of events applied.
func (w *World) runBatch() int {
	first := <-w.events
	deadline := time.Now().Add(w.maxAge)
	w.apply(first)
	n := 1
	for n < w.maxEvents && time.Now().Before(deadline) {
		select {
		case ev := <-w.events:
			w.apply(ev)
			n++
		default:
			w.commit()
			return n
		}
	}
	w.commit()
	return n
}

func (w *World) apply(ev Event) {
	switch ev.Kind {
	case EventJoin:
		c := ev.Client
		w.clients[c] = true
		w.joined[c] = true
		if _, ok := w.players[c.PlayerID]; !ok {
			// New players start in the center room.
			w.players[c.PlayerID] = Pos{}
			w.dirtyPlayers[c.PlayerID] = true
			w.clear(Pos{})
		}
		w.online[c.PlayerID]++
		w.changed[c.PlayerID] = true
	case EventLeave:
		w.drop(ev.Client)
	case EventMove:
		if w.clients[ev.Client] {
			w.move(ev.Client.PlayerID, ev.Dir)
		}
	}
}

// move moves a player one room and clears the room they enter.
// North is -y, matching screen coordinates.
func (w *World) move(id, dir string) bool {
	p := w.players[id]
	switch dir {
	case "n":
		p.Y--
	case "s":
		p.Y++
	case "e":
		p.X++
	case "w":
		p.X--
	default:
		return false
	}
	if w.rooms[p] == nil {
		return false // Past the world edge.
	}
	w.players[id] = p
	w.dirtyPlayers[id] = true
	w.changed[id] = true
	w.clear(p)
	return true
}

func (w *World) clear(p Pos) {
	if r := w.rooms[p]; !r.IsClear {
		r.IsClear = true
		w.newlyCleared = append(w.newlyCleared, p)
	}
}

func (w *World) roomMsg(p Pos) roomMsg {
	r := w.rooms[p]
	return roomMsg{X: p.X, Y: p.Y, Temperature: r.Temperature, Ore: r.Ore}
}

func (w *World) commit() {
	if len(w.dirtyPlayers) > 0 || len(w.newlyCleared) > 0 {
		save := map[string]Pos{}
		for id := range w.dirtyPlayers {
			save[id] = w.players[id]
		}
		if err := w.store.Save(save, w.newlyCleared); err != nil {
			// Memory and disk would disagree. Exit and let a restart reload from disk.
			log.Fatalf("save failed: %v", err)
		}
	}

	// Build the outbox, then reset the batch before sending: a slow client
	// dropped while sending is a change that belongs to the next batch.
	var update []byte
	if len(w.changed) > 0 || len(w.newlyCleared) > 0 {
		msg := updateMsg{Type: "update", Players: map[string]Pos{}}
		for _, p := range w.newlyCleared {
			msg.Rooms = append(msg.Rooms, w.roomMsg(p))
		}
		for id := range w.changed {
			if w.online[id] > 0 {
				msg.Players[id] = w.players[id]
			} else {
				msg.Gone = append(msg.Gone, id)
			}
		}
		update = mustMarshal(msg)
	}
	joined := w.joined

	clear(w.dirtyPlayers)
	clear(w.changed)
	w.newlyCleared = nil
	w.joined = map[*Client]bool{}

	for c := range w.clients {
		if joined[c] {
			w.sendTo(c, w.snapshot(c))
		} else if update != nil {
			w.sendTo(c, update)
		}
	}
}

func (w *World) snapshot(c *Client) []byte {
	msg := snapshotMsg{
		Type:    "snapshot",
		You:     c.PlayerID,
		Radius:  worldRadius,
		Players: map[string]Pos{},
		Rooms:   []roomMsg{},
	}
	for id := range w.online {
		msg.Players[id] = w.players[id]
	}
	for p, r := range w.rooms {
		if r.IsClear {
			msg.Rooms = append(msg.Rooms, w.roomMsg(p))
		}
	}
	return mustMarshal(msg)
}

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		log.Fatalf("marshal: %v", err)
	}
	return b
}

// sendTo never blocks the game thread. A client too slow to keep up is
// disconnected, and it gets a fresh snapshot when it reconnects.
func (w *World) sendTo(c *Client, msg []byte) {
	select {
	case c.send <- msg:
	default:
		w.drop(c)
	}
}

func (w *World) drop(c *Client) {
	delete(w.joined, c)
	if !w.clients[c] {
		return
	}
	delete(w.clients, c)
	close(c.send)
	w.online[c.PlayerID]--
	if w.online[c.PlayerID] == 0 {
		delete(w.online, c.PlayerID)
		w.changed[c.PlayerID] = true
	}
}
