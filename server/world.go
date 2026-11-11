package main

import (
	"encoding/json"
	"log"
	"time"
)

const (
	worldRadius    = 5
	playerID       = 1 // Hard-coded until login exists.
	batchMaxEvents = 256
	batchMaxAge    = 100 * time.Millisecond
	eventQueueSize = 1024
	clientSendSize = 16
)

// Client is one websocket connection. The game thread sends to it without
// blocking; a writer goroutine forwards messages to the socket.
type Client struct {
	send chan []byte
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

type stateMsg struct {
	Type   string `json:"type"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Radius int    `json:"radius"`
}

// World owns all game state. Only the goroutine running Run touches it;
// everything else talks to it through the events channel.
type World struct {
	events chan Event
	store  *Store

	x, y    int
	dirty   bool
	clients map[*Client]bool
	notify  map[*Client]bool // Outbox: clients to send the current state to after the next commit.

	maxEvents int
	maxAge    time.Duration
}

func NewWorld(store *Store) (*World, error) {
	x, y, err := store.LoadAvatar(playerID)
	if err != nil {
		return nil, err
	}
	return &World{
		events:    make(chan Event, eventQueueSize),
		store:     store,
		x:         x,
		y:         y,
		clients:   map[*Client]bool{},
		notify:    map[*Client]bool{},
		maxEvents: batchMaxEvents,
		maxAge:    batchMaxAge,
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
		w.clients[ev.Client] = true
		w.notify[ev.Client] = true
	case EventLeave:
		w.drop(ev.Client)
	case EventMove:
		if w.move(ev.Dir) {
			w.dirty = true
		} else {
			// Tell the sender the move was rejected by resending the unchanged state.
			w.notify[ev.Client] = true
		}
	}
}

// move moves the avatar one room. North is -y, matching screen coordinates.
func (w *World) move(dir string) bool {
	x, y := w.x, w.y
	switch dir {
	case "n":
		y--
	case "s":
		y++
	case "e":
		x++
	case "w":
		x--
	default:
		return false
	}
	if x*x+y*y > worldRadius*worldRadius {
		return false
	}
	w.x, w.y = x, y
	return true
}

func (w *World) commit() {
	if w.dirty {
		if err := w.store.SaveAvatar(playerID, w.x, w.y); err != nil {
			// Memory and disk would disagree. Exit and let a restart reload from disk.
			log.Fatalf("save failed: %v", err)
		}
		w.dirty = false
		for c := range w.clients {
			w.notify[c] = true
		}
	}
	if len(w.notify) == 0 {
		return
	}
	msg, err := json.Marshal(stateMsg{Type: "state", X: w.x, Y: w.y, Radius: worldRadius})
	if err != nil {
		log.Fatalf("marshal state: %v", err)
	}
	for c := range w.notify {
		if w.clients[c] {
			w.sendTo(c, msg)
		}
	}
	clear(w.notify)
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
	if w.clients[c] {
		delete(w.clients, c)
		close(c.send)
	}
	delete(w.notify, c)
}
