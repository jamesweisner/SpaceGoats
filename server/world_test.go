package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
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
	// Most tests are about other things than fighting, so they get a world
	// without enemies. This isn't saved, so it is the same after a reload.
	for _, r := range w.rooms {
		r.Enemies = nil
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
	if got := w.players["a"].Pos; got != (Pos{1, -1}) {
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
		if up.Players["a"] != (Pos{0, 1}) || len(up.Rooms) != 1 || !reflect.DeepEqual(up.Rooms[0], w.roomMsg(Pos{0, 1})) {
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
	if got := w.players["a"].Pos; got != (Pos{1, -1}) {
		t.Fatalf("reloaded at %v, want {1 -1}", got)
	}
	cleared := 0
	for p, r := range w.rooms {
		if !reflect.DeepEqual(*r, *before[p]) {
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
	if len(s.Rooms) != 1 || !reflect.DeepEqual(s.Rooms[0], w.roomMsg(Pos{0, 0})) {
		t.Fatalf("snapshot rooms %+v, want only the start room", s.Rooms)
	}
}

func TestUpgradeSyncsAllClients(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	fast := []time.Duration{10 * time.Millisecond, 10 * time.Millisecond}
	w.buildTimes = map[Network][]time.Duration{Roads: fast, Power: fast}
	a, b := newClient("a"), newClient("b")
	join(t, w, a)
	join(t, w, b)
	<-a.send // Update from b joining.

	// Starting both jobs in one batch: everyone sees the room under construction.
	w.events <- Event{Kind: EventUpgrade, Client: a, Pos: Pos{}, Network: Roads}
	w.events <- Event{Kind: EventUpgrade, Client: b, Pos: Pos{}, Network: Power}
	w.runBatch()
	for _, c := range []*Client{a, b} {
		var up updateMsg
		recv(t, c, &up)
		if len(up.Rooms) != 1 || up.Rooms[0].Roads != 1 || up.Rooms[0].Power != 1 {
			t.Fatalf("client %s got %+v, want the start room at the starting levels", c.PlayerID, up)
		}
		for _, n := range []Network{Roads, Power} {
			if p, ok := up.Rooms[0].Constructing[n]; !ok || p.Duration != 10 || p.Elapsed < 0 || p.Elapsed > 10 {
				t.Fatalf("client %s got %s progress %+v (found %v), want a 10ms job just started", c.PlayerID, n, p, ok)
			}
		}
	}
	if w.upgrade(Pos{}, Roads) || w.upgrade(Pos{}, Power) {
		t.Fatal("started a second job for a network already under construction")
	}

	// The timers go off: everyone sees the finished roads and power.
	for w.roomMsg(Pos{}).Power != 2 || w.roomMsg(Pos{}).Roads != 2 {
		w.runBatch()
	}
	want := w.roomMsg(Pos{})
	if len(want.Constructing) != 0 {
		t.Fatalf("room %+v, want nothing constructing", want)
	}
	for _, c := range []*Client{a, b} {
		var up updateMsg
		for len(c.send) > 0 {
			up = updateMsg{} // Unmarshal merges into existing maps, so start fresh.
			recv(t, c, &up)  // The last update has the finished room.
		}
		if len(up.Rooms) != 1 || !reflect.DeepEqual(up.Rooms[0], want) {
			t.Fatalf("client %s got %+v, want %+v", c.PlayerID, up, want)
		}
	}
}

func TestUpgradeRejected(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	join(t, w, newClient("a"))
	for _, n := range []Network{Roads, Power} {
		if w.upgrade(Pos{1, 0}, n) {
			t.Fatalf("upgraded %s in an unexplored room", n)
		}
		if w.upgrade(Pos{worldRadius + 1, 0}, n) {
			t.Fatalf("upgraded %s in a room outside the world", n)
		}
		*w.rooms[Pos{}].level(n) = networkMax[n]
		if w.upgrade(Pos{}, n) {
			t.Fatalf("upgraded %s past the top level", n)
		}
	}
	if w.upgrade(Pos{}, "water") {
		t.Fatal("upgraded an unknown network")
	}
}

func TestNetworksStayConnected(t *testing.T) {
	for _, n := range []Network{Roads, Power} {
		w := newTestWorld(t, tempDB(t))
		join(t, w, newClient("a"))
		w.move("a", "e")
		w.move("a", "e") // Clears (1,0) and (2,0); only the center is on the network.
		if w.upgrade(Pos{2, 0}, n) {
			t.Fatalf("%s: upgraded a room with no adjacent network", n)
		}
		if !w.upgrade(Pos{1, 0}, n) {
			t.Fatalf("%s: could not upgrade a room next to the center", n)
		}
		w.finish(job{Pos{1, 0}, n})
		if w.upgrade(Pos{1, 0}, n) {
			t.Fatalf("%s: upgraded past the best neighbor's level", n)
		}
		if !w.upgrade(Pos{2, 0}, n) {
			t.Fatalf("%s: could not extend the network", n)
		}
		w.finish(job{Pos{2, 0}, n})
		// The center has no limit, and lets its neighbor follow.
		if !w.upgrade(Pos{}, n) {
			t.Fatalf("%s: could not upgrade the center", n)
		}
		w.finish(job{Pos{}, n})
		if !w.upgrade(Pos{1, 0}, n) {
			t.Fatalf("%s: could not upgrade a room next to a better network", n)
		}
	}
}

func TestNetworksAreIndependent(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	join(t, w, newClient("a"))
	w.move("a", "e")
	w.rooms[Pos{}].Power = 0
	if w.upgrade(Pos{1, 0}, Power) {
		t.Fatal("power followed the road network")
	}
	if !w.upgrade(Pos{1, 0}, Roads) {
		t.Fatal("roads blocked by the power grid")
	}
}

func TestConstructionPersistsAcrossRestart(t *testing.T) {
	path := tempDB(t)
	w := newTestWorld(t, path)
	c := newClient("a")
	join(t, w, c)
	w.rooms[Pos{}].Roads = 2
	w.events <- Event{Kind: EventUpgrade, Client: c, Pos: Pos{}, Network: Power}
	w.runBatch()
	j := job{Pos{}, Power}
	want := w.constructions[j]
	w.store.Close()

	w = newTestWorld(t, path)
	if got := w.rooms[Pos{}].Roads; got != 2 {
		t.Fatalf("reloaded roads %d, want 2", got)
	}
	if got, ok := w.constructions[j]; !ok || got.StartedAt.UnixMilli() != want.StartedAt.UnixMilli() ||
		got.DoneAt.UnixMilli() != want.DoneAt.UnixMilli() {
		t.Fatalf("reloaded construction %v (found %v), want %v", got, ok, want)
	}
	if _, ok := w.constructions[job{Pos{}, Roads}]; ok {
		t.Fatal("reloaded a roads job that was never started")
	}
}

// stash puts discoverables in a room, replacing what generation put there.
func stash(w *World, p Pos, names ...string) {
	w.rooms[p].Discoverables = names
}

func TestCollectSyncsAllClients(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	a, b := newClient("a"), newClient("b")
	join(t, w, a)
	join(t, w, b)
	<-a.send // Update from b joining.
	stash(w, Pos{}, "Clover", "Gas Mask", "Clover")

	w.events <- Event{Kind: EventCollect, Client: a, Name: "Clover"}
	w.runBatch()
	for _, c := range []*Client{a, b} {
		var up updateMsg
		recv(t, c, &up)
		if len(up.Rooms) != 1 || !reflect.DeepEqual(up.Rooms[0].Discoverables, []string{"Gas Mask", "Clover"}) {
			t.Fatalf("client %s got rooms %+v, want one Clover gone", c.PlayerID, up.Rooms)
		}
		if len(up.Discoveries) != len(discoverables) {
			t.Fatalf("client %s got %d discoveries, want %d", c.PlayerID, len(up.Discoveries), len(discoverables))
		}
		for _, d := range up.Discoveries {
			want := 0
			if d.Name == "Clover" {
				want = 1
			}
			if d.Found != want || d.Remaining != discoverableCopies-want {
				t.Fatalf("client %s got %+v, want %d found", c.PlayerID, d, want)
			}
		}
	}
}

func TestCollectRejected(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	join(t, w, newClient("a"))
	stash(w, Pos{}, "Clover")
	stash(w, Pos{1, 0}, "Gas Mask")
	if w.collect("a", "Gas Mask") {
		t.Fatal("collected from a room the player is not in")
	}
	if !w.collect("a", "Clover") {
		t.Fatal("could not collect from the player's room")
	}
	if w.collect("a", "Clover") {
		t.Fatal("collected the same discoverable twice")
	}
	if w.discovered["Clover"] != 1 || w.discovered["Gas Mask"] != 0 {
		t.Fatalf("discovered %v, want one Clover", w.discovered)
	}
}

func TestDiscoveriesPersistAcrossRestart(t *testing.T) {
	path := tempDB(t)
	w := newTestWorld(t, path)
	c := newClient("a")
	join(t, w, c)
	stash(w, Pos{}, "Goatnip", "Weed Eater")
	w.events <- Event{Kind: EventCollect, Client: c, Name: "Goatnip"}
	w.runBatch()
	w.store.Close()

	w = newTestWorld(t, path)
	if got := w.rooms[Pos{}].Discoverables; !reflect.DeepEqual(got, []string{"Weed Eater"}) {
		t.Fatalf("reloaded room discoverables %v, want [Weed Eater]", got)
	}
	if w.discovered["Goatnip"] != 1 || len(w.discovered) != 1 {
		t.Fatalf("reloaded discovered %v, want one Goatnip", w.discovered)
	}
}
