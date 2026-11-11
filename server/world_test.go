package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func newTestWorld(t *testing.T, dbPath string) *World {
	t.Helper()
	store, err := OpenStore(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	w, err := NewWorld(store)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func tempDB(t *testing.T) string {
	return filepath.Join(t.TempDir(), "world.db")
}

func TestMove(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	w.move("n")
	w.move("e")
	if w.x != 1 || w.y != -1 {
		t.Fatalf("got (%d,%d), want (1,-1)", w.x, w.y)
	}
	if w.move("up") {
		t.Fatal("unknown direction accepted")
	}
}

func TestMoveStopsAtWorldEdge(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	for i := 0; i < worldRadius; i++ {
		if !w.move("e") {
			t.Fatalf("move %d rejected inside the world", i+1)
		}
	}
	if w.move("e") {
		t.Fatal("moved past the world edge")
	}
	if w.x != worldRadius {
		t.Fatalf("x = %d, want %d", w.x, worldRadius)
	}
}

// queueMoves queues n moves that alternate east and west so they all succeed.
func queueMoves(w *World, n int) {
	for i := 0; i < n; i++ {
		dir := "e"
		if i%2 == 1 {
			dir = "w"
		}
		w.events <- Event{Kind: EventMove, Dir: dir}
	}
}

func TestBatchCutWhenQueueEmpty(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	queueMoves(w, 3)
	if n := w.runBatch(); n != 3 {
		t.Fatalf("batch size %d, want 3", n)
	}
}

func TestBatchCutAtSizeCap(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	queueMoves(w, batchMaxEvents+10)
	if n := w.runBatch(); n != batchMaxEvents {
		t.Fatalf("batch size %d, want %d", n, batchMaxEvents)
	}
	if n := w.runBatch(); n != 10 {
		t.Fatalf("second batch size %d, want 10", n)
	}
}

func TestBatchCutAtAgeCap(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	w.maxAge = 0 // Every batch is already too old after its first event.
	queueMoves(w, 3)
	if n := w.runBatch(); n != 1 {
		t.Fatalf("batch size %d, want 1", n)
	}
}

func TestClientsGetStateAfterCommit(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	a := &Client{send: make(chan []byte, clientSendSize)}
	b := &Client{send: make(chan []byte, clientSendSize)}
	w.events <- Event{Kind: EventJoin, Client: a}
	w.events <- Event{Kind: EventJoin, Client: b}
	w.events <- Event{Kind: EventMove, Client: a, Dir: "s"}
	w.runBatch()

	for name, c := range map[string]*Client{"a": a, "b": b} {
		if len(c.send) != 1 {
			t.Fatalf("client %s got %d messages, want 1", name, len(c.send))
		}
		var got stateMsg
		if err := json.Unmarshal(<-c.send, &got); err != nil {
			t.Fatal(err)
		}
		if got.X != 0 || got.Y != 1 {
			t.Fatalf("client %s got (%d,%d), want (0,1)", name, got.X, got.Y)
		}
	}
}

func TestRejectedMoveNotifiesOnlySender(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	a := &Client{send: make(chan []byte, clientSendSize)}
	b := &Client{send: make(chan []byte, clientSendSize)}
	w.events <- Event{Kind: EventJoin, Client: a}
	w.events <- Event{Kind: EventJoin, Client: b}
	w.runBatch()
	<-a.send
	<-b.send

	w.events <- Event{Kind: EventMove, Client: a, Dir: "up"}
	w.runBatch()
	if len(a.send) != 1 || len(b.send) != 0 {
		t.Fatalf("a got %d, b got %d; want 1 and 0", len(a.send), len(b.send))
	}
}

func TestPositionPersistsAcrossRestart(t *testing.T) {
	path := tempDB(t)

	w := newTestWorld(t, path)
	w.events <- Event{Kind: EventMove, Dir: "e"}
	w.events <- Event{Kind: EventMove, Dir: "n"}
	w.runBatch()
	w.store.Close()

	w = newTestWorld(t, path)
	if w.x != 1 || w.y != -1 {
		t.Fatalf("reloaded (%d,%d), want (1,-1)", w.x, w.y)
	}
}
