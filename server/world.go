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
	roadsMax       = 4               // Maglev Superhighways.
	buildTime      = 1 * time.Second // Hard-coded for now: every construction job takes this long.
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
	EventUpgradeRoads // A player asked to upgrade a room's roads.
	EventBuilt        // A construction timer went off.
)

type Event struct {
	Kind   EventKind
	Client *Client
	Dir    string // For EventMove: "n", "s", "e" or "w".
	Pos    Pos    // For EventUpgradeRoads and EventBuilt: the room.
}

// roomMsg is what players may see of a room. Only cleared rooms are sent.
type roomMsg struct {
	X            int     `json:"x"`
	Y            int     `json:"y"`
	Temperature  int     `json:"temperature"`
	Ore          float64 `json:"ore"`
	Roads        int     `json:"roads"`
	Constructing bool    `json:"constructing"` // A road upgrade is under construction.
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
	Rooms   []roomMsg      `json:"rooms,omitempty"`   // Rooms newly cleared or otherwise changed.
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

	// Road upgrades under construction, by when they finish. One per room at a time.
	constructions map[Pos]time.Time

	// Changes made by the current batch.
	dirtyPlayers map[string]bool  // To save.
	changed      map[string]bool  // To broadcast: moved, came online or went offline.
	dirtyRooms   map[Pos]bool     // To save and broadcast: cleared, or roads or constructions changed.
	joined       map[*Client]bool // To send a snapshot.

	maxEvents int
	maxAge    time.Duration
	buildTime time.Duration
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
	constructions, err := store.LoadConstructions()
	if err != nil {
		return nil, err
	}
	w := &World{
		events:        make(chan Event, eventQueueSize),
		store:         store,
		players:       players,
		rooms:         rooms,
		clients:       map[*Client]bool{},
		online:        map[string]int{},
		constructions: constructions,
		dirtyPlayers:  map[string]bool{},
		changed:       map[string]bool{},
		dirtyRooms:    map[Pos]bool{},
		joined:        map[*Client]bool{},
		maxEvents:     batchMaxEvents,
		maxAge:        batchMaxAge,
		buildTime:     buildTime,
	}
	// Restart the timers of jobs that were under construction. Overdue ones finish right away.
	for p, doneAt := range constructions {
		w.schedule(p, doneAt)
	}
	return w, nil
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
	case EventUpgradeRoads:
		if w.clients[ev.Client] {
			w.upgradeRoads(ev.Pos)
		}
	case EventBuilt:
		w.finishRoads(ev.Pos)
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
		w.dirtyRooms[p] = true
	}
}

// upgradeRoads starts a job that raises a cleared room's roads by one level
// when its timer goes off. A room builds one upgrade at a time.
func (w *World) upgradeRoads(p Pos) bool {
	r := w.rooms[p]
	if r == nil || !r.IsClear || r.Roads >= w.roadLimit(p) {
		return false
	}
	if _, busy := w.constructions[p]; busy {
		return false
	}
	doneAt := time.Now().Add(w.buildTime)
	w.constructions[p] = doneAt
	w.dirtyRooms[p] = true
	w.schedule(p, doneAt)
	return true
}

// roadLimit is the highest level a room's roads may reach. The center room's
// roads go up to roadsMax; every other room's may not exceed its best
// neighbor's. So roads never outclass their path back to the center, and
// there is one network with no islands.
func (w *World) roadLimit(p Pos) int {
	if p == (Pos{}) {
		return roadsMax
	}
	limit := 0
	for _, n := range []Pos{{p.X, p.Y - 1}, {p.X, p.Y + 1}, {p.X + 1, p.Y}, {p.X - 1, p.Y}} {
		if r := w.rooms[n]; r != nil {
			limit = max(limit, r.Roads)
		}
	}
	return limit
}

// schedule queues an EventBuilt for the room when its job is due.
func (w *World) schedule(p Pos, doneAt time.Time) {
	time.AfterFunc(time.Until(doneAt), func() {
		w.events <- Event{Kind: EventBuilt, Pos: p}
	})
}

func (w *World) finishRoads(p Pos) {
	if _, ok := w.constructions[p]; !ok {
		return
	}
	delete(w.constructions, p)
	w.rooms[p].Roads++
	w.dirtyRooms[p] = true
}

func (w *World) roomMsg(p Pos) roomMsg {
	r := w.rooms[p]
	_, constructing := w.constructions[p]
	return roomMsg{X: p.X, Y: p.Y, Temperature: r.Temperature, Ore: r.Ore, Roads: r.Roads, Constructing: constructing}
}

func (w *World) commit() {
	if len(w.dirtyPlayers) > 0 || len(w.dirtyRooms) > 0 {
		players := map[string]Pos{}
		for id := range w.dirtyPlayers {
			players[id] = w.players[id]
		}
		rooms := map[Pos]Room{}
		constructions := map[Pos]time.Time{}
		for p := range w.dirtyRooms {
			rooms[p] = *w.rooms[p]
			constructions[p] = w.constructions[p] // Zero if the room has no job.
		}
		if err := w.store.Save(players, rooms, constructions); err != nil {
			// Memory and disk would disagree. Exit and let a restart reload from disk.
			log.Fatalf("save failed: %v", err)
		}
	}

	// Build the outbox, then reset the batch before sending: a slow client
	// dropped while sending is a change that belongs to the next batch.
	var update []byte
	if len(w.changed) > 0 || len(w.dirtyRooms) > 0 {
		msg := updateMsg{Type: "update", Players: map[string]Pos{}}
		for p := range w.dirtyRooms {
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
	clear(w.dirtyRooms)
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
