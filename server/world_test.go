package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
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

func newClient(playerID string) *Client {
	return &Client{PlayerID: playerID, send: make(chan []byte, clientSendSize)}
}

// join connects a client and drains the snapshot it gets.
func join(t *testing.T, w *World, c *Client) {
	t.Helper()
	w.events <- Event{Kind: EventJoin, Client: c}
	w.runBatch()
	var s snapshotMsg
	recv(t, c, &s)
	if s.Type != "snapshot" {
		t.Fatalf("got %q, want snapshot", s.Type)
	}
}

func recv(t *testing.T, c *Client, v any) {
	t.Helper()
	select {
	case msg := <-c.send:
		if err := json.Unmarshal(msg, v); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("client %s got no message", c.PlayerID)
	}
}

func TestMoveClearsRooms(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	join(t, w, newClient("a"))
	if !w.rooms[Pos{0, 0}].IsClear {
		t.Fatal("start room not cleared")
	}
	w.move("a", "n")
	w.move("a", "e")
	if got := w.players["a"]; got != (Pos{1, -1}) {
		t.Fatalf("at %v, want {1 -1}", got)
	}
	if !w.rooms[Pos{0, -1}].IsClear || !w.rooms[Pos{1, -1}].IsClear {
		t.Fatal("entered rooms not cleared")
	}
	if w.rooms[Pos{1, 0}].IsClear {
		t.Fatal("unvisited room cleared")
	}
	if w.move("a", "up") {
		t.Fatal("unknown direction accepted")
	}
}

func TestMoveStopsAtWorldEdge(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	join(t, w, newClient("a"))
	for i := 0; i < worldRadius; i++ {
		if !w.move("a", "e") {
			t.Fatalf("move %d rejected inside the world", i+1)
		}
	}
	if w.move("a", "e") {
		t.Fatal("moved past the world edge")
	}
}

// queueMoves queues n moves that alternate east and west so they all succeed.
func queueMoves(c *Client, w *World, n int) {
	for i := 0; i < n; i++ {
		dir := "e"
		if i%2 == 1 {
			dir = "w"
		}
		w.events <- Event{Kind: EventMove, Client: c, Dir: dir}
	}
}

func TestBatchCutWhenQueueEmpty(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	c := newClient("a")
	join(t, w, c)
	queueMoves(c, w, 3)
	if n := w.runBatch(); n != 3 {
		t.Fatalf("batch size %d, want 3", n)
	}
}

func TestBatchCutAtSizeCap(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	c := newClient("a")
	join(t, w, c)
	queueMoves(c, w, batchMaxEvents+10)
	if n := w.runBatch(); n != batchMaxEvents {
		t.Fatalf("batch size %d, want %d", n, batchMaxEvents)
	}
	if n := w.runBatch(); n != 10 {
		t.Fatalf("second batch size %d, want 10", n)
	}
}

func TestBatchCutAtAgeCap(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	c := newClient("a")
	join(t, w, c)
	w.maxAge = 0 // Every batch is already too old after its first event.
	queueMoves(c, w, 3)
	if n := w.runBatch(); n != 1 {
		t.Fatalf("batch size %d, want 1", n)
	}
}

func TestMultiplayerUpdates(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	a, b := newClient("a"), newClient("b")
	join(t, w, a)

	// B joining: A hears B came online; B's snapshot includes A.
	w.events <- Event{Kind: EventJoin, Client: b}
	w.runBatch()
	var up updateMsg
	recv(t, a, &up)
	if _, ok := up.Players["b"]; !ok {
		t.Fatalf("a's update %+v missing b", up)
	}
	var snap snapshotMsg
	recv(t, b, &snap)
	if snap.You != "b" || len(snap.Players) != 2 {
		t.Fatalf("b's snapshot %+v, want you=b and 2 players", snap)
	}

	// A moving: both hear about the move and the newly cleared room, with its properties.
	w.events <- Event{Kind: EventMove, Client: a, Dir: "s"}
	w.runBatch()
	for _, c := range []*Client{a, b} {
		var up updateMsg
		recv(t, c, &up)
		if up.Players["a"] != (Pos{0, 1}) || len(up.Rooms) != 1 || up.Rooms[0] != w.roomMsg(Pos{0, 1}) {
			t.Fatalf("client %s got %+v", c.PlayerID, up)
		}
	}

	// B leaving: A hears B is gone.
	w.events <- Event{Kind: EventLeave, Client: b}
	w.runBatch()
	up = updateMsg{}
	recv(t, a, &up)
	if len(up.Gone) != 1 || up.Gone[0] != "b" {
		t.Fatalf("a's update %+v, want b gone", up)
	}
}

func TestSamePlayerTwoClients(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	tab1, tab2 := newClient("a"), newClient("a")
	join(t, w, tab1)
	join(t, w, tab2)
	<-tab1.send // Update from tab2 joining.

	// Closing one tab leaves the player online.
	w.events <- Event{Kind: EventLeave, Client: tab2}
	w.runBatch()
	if w.online["a"] != 1 || len(tab1.send) != 0 {
		t.Fatalf("online=%d, tab1 queued %d; want 1 and 0", w.online["a"], len(tab1.send))
	}
}

func TestStatePersistsAcrossRestart(t *testing.T) {
	path := tempDB(t)

	w := newTestWorld(t, path)
	c := newClient("a")
	join(t, w, c)
	w.events <- Event{Kind: EventMove, Client: c, Dir: "e"}
	w.events <- Event{Kind: EventMove, Client: c, Dir: "n"}
	w.runBatch()
	w.store.Close()

	before := w.rooms

	w = newTestWorld(t, path)
	if got := w.players["a"]; got != (Pos{1, -1}) {
		t.Fatalf("reloaded at %v, want {1 -1}", got)
	}
	cleared := 0
	for p, r := range w.rooms {
		if *r != *before[p] {
			t.Fatalf("room %v reloaded as %+v, want %+v", p, *r, *before[p])
		}
		if r.IsClear {
			cleared++
		}
	}
	if len(w.rooms) != len(before) || cleared != 3 {
		t.Fatalf("reloaded %d rooms with %d cleared, want %d and 3", len(w.rooms), cleared, len(before))
	}
}

func TestSnapshotHidesUnexploredRooms(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	c := newClient("a")
	w.events <- Event{Kind: EventJoin, Client: c}
	w.runBatch()
	var s snapshotMsg
	recv(t, c, &s)
	if len(s.Rooms) != 1 || s.Rooms[0] != w.roomMsg(Pos{0, 0}) {
		t.Fatalf("snapshot rooms %+v, want only the start room", s.Rooms)
	}
}

func TestUpgradeRoadsSyncsAllClients(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	w.buildTime = 10 * time.Millisecond
	a, b := newClient("a"), newClient("b")
	join(t, w, a)
	join(t, w, b)
	<-a.send // Update from b joining.

	// Starting the job: everyone sees the room under construction.
	w.events <- Event{Kind: EventUpgradeRoads, Client: a, Pos: Pos{}}
	w.runBatch()
	want := w.roomMsg(Pos{})
	if !want.Constructing || want.Roads != 1 {
		t.Fatalf("room %+v, want constructing with the starting roads", want)
	}
	for _, c := range []*Client{a, b} {
		var up updateMsg
		recv(t, c, &up)
		if len(up.Rooms) != 1 || up.Rooms[0] != want {
			t.Fatalf("client %s got %+v, want %+v", c.PlayerID, up, want)
		}
	}
	if w.upgradeRoads(Pos{}) {
		t.Fatal("started a second job in a room already under construction")
	}

	// The timer goes off: everyone sees the finished roads.
	w.runBatch()
	want = w.roomMsg(Pos{})
	if want.Constructing || want.Roads != 2 {
		t.Fatalf("room %+v, want 2 road levels and not constructing", want)
	}
	for _, c := range []*Client{a, b} {
		var up updateMsg
		recv(t, c, &up)
		if len(up.Rooms) != 1 || up.Rooms[0] != want {
			t.Fatalf("client %s got %+v, want %+v", c.PlayerID, up, want)
		}
	}
}

func TestUpgradeRoadsRejected(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	w.buildTime = time.Hour
	join(t, w, newClient("a"))
	if w.upgradeRoads(Pos{1, 0}) {
		t.Fatal("upgraded an unexplored room")
	}
	if w.upgradeRoads(Pos{worldRadius + 1, 0}) {
		t.Fatal("upgraded a room outside the world")
	}
	w.rooms[Pos{}].Roads = roadsMax
	if w.upgradeRoads(Pos{}) {
		t.Fatal("upgraded roads past the top level")
	}
}

func TestRoadsStayConnected(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	w.buildTime = time.Hour
	c := newClient("a")
	join(t, w, c)
	w.move("a", "e")
	w.move("a", "e") // Clears (1,0) and (2,0); only the center has roads.
	if w.upgradeRoads(Pos{2, 0}) {
		t.Fatal("upgraded a room with no adjacent roads")
	}
	if !w.upgradeRoads(Pos{1, 0}) {
		t.Fatal("could not upgrade a room next to the center")
	}
	w.finishRoads(Pos{1, 0})
	if w.upgradeRoads(Pos{1, 0}) {
		t.Fatal("upgraded roads past the best neighbor's")
	}
	if !w.upgradeRoads(Pos{2, 0}) {
		t.Fatal("could not extend the road network")
	}
	w.finishRoads(Pos{2, 0})
	// The center has no limit, and lets its neighbor follow.
	if !w.upgradeRoads(Pos{}) {
		t.Fatal("could not upgrade the center")
	}
	w.finishRoads(Pos{})
	if !w.upgradeRoads(Pos{1, 0}) {
		t.Fatal("could not upgrade a room next to better roads")
	}
}

func TestConstructionPersistsAcrossRestart(t *testing.T) {
	path := tempDB(t)
	w := newTestWorld(t, path)
	w.buildTime = time.Hour
	c := newClient("a")
	join(t, w, c)
	w.rooms[Pos{}].Roads = 2
	w.events <- Event{Kind: EventUpgradeRoads, Client: c, Pos: Pos{}}
	w.runBatch()
	doneAt := w.constructions[Pos{}]
	w.store.Close()

	w = newTestWorld(t, path)
	if got := w.rooms[Pos{}].Roads; got != 2 {
		t.Fatalf("reloaded roads %d, want 2", got)
	}
	if got, ok := w.constructions[Pos{}]; !ok || got.UnixMilli() != doneAt.UnixMilli() {
		t.Fatalf("reloaded construction %v (found %v), want %v", got, ok, doneAt)
	}
}
