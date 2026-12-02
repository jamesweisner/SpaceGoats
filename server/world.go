package main

import (
	"encoding/json"
	"log"
	"math/rand/v2"
	"slices"
	"time"
)

const (
	worldRadius    = 25 // 51x51 rooms across.
	batchMaxEvents = 256
	batchMaxAge    = 100 * time.Millisecond
	eventQueueSize = 1024
	clientSendSize = 64
)

// Network is a kind of infrastructure that rooms build in levels and that
// spreads outward from the center room: roads or power.
type Network string

const (
	Roads Network = "roads"
	Power Network = "power"
)

// networkMax is each network's top level: Maglev Superhighways and high voltage.
var networkMax = map[Network]int{Roads: 4, Power: 2}

// buildTimes is how long each network's upgrades take: the first entry builds
// level 1, the second level 2, and so on.
var buildTimes = map[Network][]time.Duration{
	Roads: {10 * time.Second, 60 * time.Second, 10 * time.Minute, time.Hour},
	Power: {10 * time.Second, 5 * time.Minute},
}

// job identifies a construction job: one network's upgrade in one room.
type job struct {
	Pos     Pos
	Network Network
}

// construction is when a job started and when it finishes.
type construction struct {
	StartedAt time.Time
	DoneAt    time.Time
}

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
	EventUpgrade // A player asked to upgrade a room's roads or power.
	EventBuilt   // A construction timer went off.
	EventCollect // A player asked to collect a discoverable from the room they are in.
	EventAttack  // A player attacked an enemy in their battle.
	EventRetreat // A player closed their battle.
)

type Event struct {
	Kind    EventKind
	Client  *Client
	Dir     string  // For EventMove: "n", "s", "e" or "w".
	Pos     Pos     // For EventUpgrade and EventBuilt: the room.
	Network Network // For EventUpgrade and EventBuilt: what is being built.
	Name    string  // For EventCollect: the discoverable. For EventAttack: the weapon.
	Target  int     // For EventAttack: the enemy's ID.
}

// roomMsg is what players may see of a room. Only cleared rooms are sent.
type roomMsg struct {
	X             int                     `json:"x"`
	Y             int                     `json:"y"`
	Temperature   int                     `json:"temperature"`
	Ore           float64                 `json:"ore"`
	Roads         int                     `json:"roads"`
	Power         int                     `json:"power"`
	Constructing  map[Network]progressMsg `json:"constructing"`  // Networks with an upgrade under construction.
	Discoverables []string                `json:"discoverables"` // Not yet collected.
}

// discoveryMsg is how many of one discoverable players have found, and how
// many are still out in the world.
type discoveryMsg struct {
	Name      string `json:"name"`
	Kind      Kind   `json:"kind"`
	Found     int    `json:"found"`
	Remaining int    `json:"remaining"`
}

// progressMsg is how far along a construction job is. It gives durations
// rather than times, since the server's and the client's clocks may not agree.
type progressMsg struct {
	Elapsed  int64 `json:"elapsed"`  // Milliseconds since the job started, as of sending.
	Duration int64 `json:"duration"` // Milliseconds the whole job takes.
}

// snapshotMsg is the full state a client needs, sent when it connects.
type snapshotMsg struct {
	Type        string         `json:"type"`
	You         string         `json:"you"`
	Radius      int            `json:"radius"`
	Players     map[string]Pos `json:"players"` // Online players only.
	Rooms       []roomMsg      `json:"rooms"`   // Cleared rooms only.
	Discoveries []discoveryMsg `json:"discoveries"`
	Samples     []sampleMsg    `json:"samples"`
}

// updateMsg is what changed in one batch, sent to clients that already have a snapshot.
type updateMsg struct {
	Type        string         `json:"type"`
	Players     map[string]Pos `json:"players,omitempty"`     // Players who moved or came online.
	Gone        []string       `json:"gone,omitempty"`        // Players who went offline.
	Rooms       []roomMsg      `json:"rooms,omitempty"`       // Rooms newly cleared or otherwise changed.
	Discoveries []discoveryMsg `json:"discoveries,omitempty"` // All of them, when any changed.
	Samples     []sampleMsg    `json:"samples,omitempty"`     // All of them, when any changed.
}

// World owns all game state. Only the goroutine running Run touches it;
// everything else talks to it through the events channel.
type World struct {
	events chan Event
	store  *Store

	players    map[string]*Player // Every player who has ever joined, online or not.
	rooms      map[Pos]*Room      // Every room in the world.
	discovered map[string]int     // How many of each discoverable players have collected.
	samples    map[string]int     // How many biological samples of each enemy class the city holds.
	clients    map[*Client]bool
	online     map[string]int // Connected clients per player.
	fighting   map[string]Pos // Players in a battle, and the room it is fought over.
	rng        *rand.Rand     // For chances in battle.

	// Upgrades under construction. One per network per room at a time.
	constructions map[job]construction

	// Changes made by the current batch.
	dirtyPlayers    map[string]bool  // To save.
	changed         map[string]bool  // To broadcast: moved, came online or went offline.
	dirtyRooms      map[Pos]bool     // To save, and to broadcast if cleared: cleared, or roads, constructions, discoverables or enemies changed.
	dirtyDiscovered map[string]bool  // To save, and to broadcast the discoveries.
	dirtySamples    map[string]bool  // To save, and to broadcast the samples.
	dirtyBattles    map[Pos]bool     // To send to everyone in the battle.
	leftBattle      map[string]bool  // Players to tell their battle is over.
	joined          map[*Client]bool // To send a snapshot.

	maxEvents  int
	maxAge     time.Duration
	buildTimes map[Network][]time.Duration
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
	discovered, err := store.LoadDiscovered()
	if err != nil {
		return nil, err
	}
	samples, err := store.LoadSamples()
	if err != nil {
		return nil, err
	}
	w := &World{
		events:          make(chan Event, eventQueueSize),
		store:           store,
		players:         players,
		rooms:           rooms,
		discovered:      discovered,
		samples:         samples,
		clients:         map[*Client]bool{},
		online:          map[string]int{},
		fighting:        map[string]Pos{},
		rng:             rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
		constructions:   constructions,
		dirtyPlayers:    map[string]bool{},
		changed:         map[string]bool{},
		dirtyRooms:      map[Pos]bool{},
		dirtyDiscovered: map[string]bool{},
		dirtySamples:    map[string]bool{},
		dirtyBattles:    map[Pos]bool{},
		leftBattle:      map[string]bool{},
		joined:          map[*Client]bool{},
		maxEvents:       batchMaxEvents,
		maxAge:          batchMaxAge,
		buildTimes:      buildTimes,
	}
	// Restart the timers of jobs that were under construction. Overdue ones finish right away.
	for j, c := range constructions {
		w.schedule(j, c.DoneAt)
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
			w.players[c.PlayerID] = newPlayer()
			w.dirtyPlayers[c.PlayerID] = true
			w.clear(Pos{})
		}
		if p, ok := w.fighting[c.PlayerID]; ok {
			w.dirtyBattles[p] = true // So the new client sees the battle too.
		}
		w.online[c.PlayerID]++
		w.changed[c.PlayerID] = true
	case EventLeave:
		w.drop(ev.Client)
	case EventMove:
		if w.clients[ev.Client] {
			w.move(ev.Client.PlayerID, ev.Dir)
		}
	case EventUpgrade:
		if w.clients[ev.Client] {
			w.upgrade(ev.Pos, ev.Network)
		}
	case EventBuilt:
		w.finish(job{ev.Pos, ev.Network})
	case EventCollect:
		if w.clients[ev.Client] {
			w.collect(ev.Client.PlayerID, ev.Name)
		}
	case EventAttack:
		if w.clients[ev.Client] {
			w.attack(ev.Client.PlayerID, ev.Name, ev.Target)
		}
	case EventRetreat:
		if w.clients[ev.Client] {
			w.leaveBattle(ev.Client.PlayerID)
		}
	}
}

// collect takes one of a discoverable from the room the player is in and adds it to the world's count.
func (w *World) collect(id, name string) bool {
	p := w.players[id].Pos
	r := w.rooms[p]
	i := slices.Index(r.Discoverables, name)
	if i < 0 {
		return false
	}
	r.Discoverables = slices.Delete(r.Discoverables, i, i+1)
	w.discovered[name]++
	w.dirtyRooms[p] = true
	w.dirtyDiscovered[name] = true
	return true
}

// discoveries is every discoverable with how many have been found and how many remain.
func (w *World) discoveries() []discoveryMsg {
	msgs := make([]discoveryMsg, len(discoverables))
	for i, d := range discoverables {
		found := w.discovered[d.Name]
		msgs[i] = discoveryMsg{Name: d.Name, Kind: d.Kind, Found: found, Remaining: discoverableCopies - found}
	}
	return msgs
}

// move moves a player one room and clears the room they enter. Moving
// leaves any battle the player was in. If the room has enemies, the player
// stays put and joins the battle for it instead. North is -y, matching screen coordinates.
func (w *World) move(id, dir string) bool {
	pl := w.players[id]
	p := pl.Pos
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
	if q, ok := w.fighting[id]; ok && q != p {
		w.leaveBattle(id)
	}
	if len(w.rooms[p].Enemies) > 0 {
		w.joinBattle(id, p)
		return false
	}
	pl.Pos = p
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

// upgrade starts a job that raises a cleared room's roads or power by one
// level when its timer goes off. Each network in a room builds one upgrade at a time.
func (w *World) upgrade(p Pos, n Network) bool {
	r := w.rooms[p]
	if r == nil || !r.IsClear || *r.level(n) >= w.limit(p, n) {
		return false
	}
	j := job{p, n}
	if _, busy := w.constructions[j]; busy {
		return false
	}
	now := time.Now()
	c := construction{StartedAt: now, DoneAt: now.Add(w.buildDuration(p, n))}
	w.constructions[j] = c
	w.dirtyRooms[p] = true
	w.schedule(j, c.DoneAt)
	return true
}

// buildDuration is how long upgrading a room's network to its next level takes.
func (w *World) buildDuration(p Pos, n Network) time.Duration {
	return w.buildTimes[n][*w.rooms[p].level(n)]
}

// limit is the highest level a room's network may reach. The center room's
// goes up to the network's top level; every other room's may not exceed its
// best neighbor's. So a network never outclasses its path back to the center,
// and each is a single network with no islands. Unknown networks are 0.
func (w *World) limit(p Pos, n Network) int {
	if p == (Pos{}) {
		return networkMax[n]
	}
	limit := 0
	for _, q := range []Pos{{p.X, p.Y - 1}, {p.X, p.Y + 1}, {p.X + 1, p.Y}, {p.X - 1, p.Y}} {
		if r := w.rooms[q]; r != nil {
			limit = max(limit, *r.level(n))
		}
	}
	return min(limit, networkMax[n])
}

// schedule queues an EventBuilt for the job when it's due.
func (w *World) schedule(j job, doneAt time.Time) {
	time.AfterFunc(time.Until(doneAt), func() {
		w.events <- Event{Kind: EventBuilt, Pos: j.Pos, Network: j.Network}
	})
}

func (w *World) finish(j job) {
	if _, ok := w.constructions[j]; !ok {
		return
	}
	delete(w.constructions, j)
	*w.rooms[j.Pos].level(j.Network)++
	w.dirtyRooms[j.Pos] = true
}

func (w *World) roomMsg(p Pos) roomMsg {
	r := w.rooms[p]
	constructing := map[Network]progressMsg{}
	for _, n := range []Network{Roads, Power} {
		if c, ok := w.constructions[job{p, n}]; ok {
			constructing[n] = progressMsg{
				Elapsed:  time.Since(c.StartedAt).Milliseconds(),
				Duration: c.DoneAt.Sub(c.StartedAt).Milliseconds(),
			}
		}
	}
	return roomMsg{X: p.X, Y: p.Y, Temperature: r.Temperature, Ore: r.Ore,
		Roads: r.Roads, Power: r.Power, Constructing: constructing,
		Discoverables: append([]string{}, r.Discoverables...)} // A copy, never null.
}

func (w *World) commit() {
	if len(w.dirtyPlayers) > 0 || len(w.dirtyRooms) > 0 || len(w.dirtyDiscovered) > 0 || len(w.dirtySamples) > 0 {
		players := map[string]Player{}
		for id := range w.dirtyPlayers {
			players[id] = *w.players[id]
		}
		rooms := map[Pos]Room{}
		constructions := map[job]construction{}
		for p := range w.dirtyRooms {
			rooms[p] = *w.rooms[p]
			for _, n := range []Network{Roads, Power} {
				j := job{p, n}
				constructions[j] = w.constructions[j] // Zero if there is no job.
			}
		}
		discovered := map[string]int{}
		for name := range w.dirtyDiscovered {
			discovered[name] = w.discovered[name]
		}
		samples := map[string]int{}
		for class := range w.dirtySamples {
			samples[class] = w.samples[class]
		}
		if err := w.store.Save(players, rooms, constructions, discovered, samples); err != nil {
			// Memory and disk would disagree. Exit and let a restart reload from disk.
			log.Fatalf("save failed: %v", err)
		}
	}

	// Build the outbox, then reset the batch before sending: a slow client
	// dropped while sending is a change that belongs to the next batch.
	msg := updateMsg{Type: "update", Players: map[string]Pos{}}
	if len(w.dirtyDiscovered) > 0 {
		msg.Discoveries = w.discoveries()
	}
	if len(w.dirtySamples) > 0 {
		msg.Samples = w.sampleCounts()
	}
	for p := range w.dirtyRooms {
		if w.rooms[p].IsClear { // Fighting changes enemies in rooms players can't see yet.
			msg.Rooms = append(msg.Rooms, w.roomMsg(p))
		}
	}
	for id := range w.changed {
		if w.online[id] > 0 {
			msg.Players[id] = w.players[id].Pos
		} else {
			msg.Gone = append(msg.Gone, id)
		}
	}
	var update []byte
	if len(msg.Players) > 0 || msg.Gone != nil || msg.Rooms != nil || msg.Discoveries != nil || msg.Samples != nil {
		update = mustMarshal(msg)
	}
	battles := map[Pos][]byte{}
	for p := range w.dirtyBattles {
		battles[p] = mustMarshal(w.battleMsg(p))
	}
	// Each client gets its snapshot or the update first, then the end of a
	// battle it left, then the battle it is in, so leaving and rejoining in one batch works.
	type delivery struct {
		c   *Client
		msg []byte
	}
	var outbox []delivery
	for c := range w.clients {
		if w.joined[c] {
			outbox = append(outbox, delivery{c, w.snapshot(c)})
		} else if update != nil {
			outbox = append(outbox, delivery{c, update})
		}
		if w.leftBattle[c.PlayerID] {
			outbox = append(outbox, delivery{c, battleEnd})
		}
		if p, ok := w.fighting[c.PlayerID]; ok && battles[p] != nil {
			outbox = append(outbox, delivery{c, battles[p]})
		}
	}

	clear(w.dirtyPlayers)
	clear(w.changed)
	clear(w.dirtyRooms)
	clear(w.dirtyDiscovered)
	clear(w.dirtySamples)
	clear(w.dirtyBattles)
	clear(w.leftBattle)
	w.joined = map[*Client]bool{}

	for _, d := range outbox {
		if w.clients[d.c] { // Not dropped for being slow earlier in this loop.
			w.sendTo(d.c, d.msg)
		}
	}
}

func (w *World) snapshot(c *Client) []byte {
	msg := snapshotMsg{
		Type:        "snapshot",
		You:         c.PlayerID,
		Radius:      worldRadius,
		Players:     map[string]Pos{},
		Rooms:       []roomMsg{},
		Discoveries: w.discoveries(),
		Samples:     w.sampleCounts(),
	}
	for id := range w.online {
		msg.Players[id] = w.players[id].Pos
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
		w.leaveBattle(c.PlayerID)
	}
}
