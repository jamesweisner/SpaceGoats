package main

import (
	"encoding/json"
	"math"
	"testing"
)

// infest puts enemies in a room, at full HP, replacing whatever was there.
func infest(w *World, p Pos, enemies ...Enemy) {
	for i := range enemies {
		enemies[i].HP = maxHP(enemies[i].Level, enemyClass(enemies[i].Class).Pool)
	}
	w.rooms[p].Enemies = enemies
}

// recvBattle reads messages until the client's latest battle message, which it returns.
func recvBattle(t *testing.T, c *Client) battleMsg {
	t.Helper()
	var last battleMsg
	for len(c.send) > 0 {
		raw := <-c.send
		var head struct{ Type string }
		if err := json.Unmarshal(raw, &head); err != nil {
			t.Fatal(err)
		}
		if head.Type == "battle" || head.Type == "battleEnd" {
			last = battleMsg{}
			if err := json.Unmarshal(raw, &last); err != nil {
				t.Fatal(err)
			}
		}
	}
	return last
}

func TestLevelFactor(t *testing.T) {
	for _, tc := range []struct {
		attacker, defender int
		want               float64
	}{{1, 1, 1}, {50, 50, 1}, {11, 1, 1.2}, {1, 11, 0.8}, {99, 1, 2.96}, {1, 99, 0.04}} {
		if got := levelFactor(tc.attacker, tc.defender); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("levelFactor(%d, %d) = %v, want %v", tc.attacker, tc.defender, got, tc.want)
		}
	}
}

func TestMaxHP(t *testing.T) {
	if got := maxHP(4, 1.5); got != 300 {
		t.Errorf("maxHP(4, 1.5) = %d, want 300", got)
	}
	if got := maxHP(2, 1); got != 141 {
		t.Errorf("maxHP(2, 1) = %d, want 141 (rounded down)", got)
	}
}

func TestStatusRoundTrip(t *testing.T) {
	s := Status{Poison: 3, Charge: 9}
	if s.String() != "30000009" {
		t.Fatalf("got %q", s.String())
	}
	got, err := parseStatus(s.String())
	if err != nil || got != s {
		t.Fatalf("parsed %v (%v), want %v", got, err, s)
	}
	for _, bad := range []string{"", "0000000", "0000000x"} {
		if _, err := parseStatus(bad); err == nil {
			t.Errorf("parsed %q", bad)
		}
	}
}

func TestMoveIntoEnemiesStartsBattle(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	c := newClient("a")
	join(t, w, c)
	infest(w, Pos{1, 0}, Enemy{ID: 7, Class: "Snarevine", Level: 3})

	w.events <- Event{Kind: EventMove, Client: c, Dir: "e"}
	w.runBatch()
	if w.players["a"].Pos != (Pos{}) || w.rooms[Pos{1, 0}].IsClear {
		t.Fatal("moved into a room with enemies")
	}
	b := recvBattle(t, c)
	if b.Type != "battle" || b.X != 1 || b.Y != 0 || len(b.Enemies) != 1 || len(b.Players) != 1 {
		t.Fatalf("got %+v, want the battle for (1,0)", b)
	}
	if e := b.Enemies[0]; e.ID != 7 || e.HP != e.MaxHP || e.MaxHP != maxHP(3, 1.0) {
		t.Fatalf("enemy %+v, want #7 at full HP", e)
	}
	if p := b.Players[0]; p.ID != "a" || p.HP != playerMaxHP {
		t.Fatalf("player %+v", p)
	}

	// Retreating ends it.
	w.events <- Event{Kind: EventRetreat, Client: c}
	w.runBatch()
	if b := recvBattle(t, c); b.Type != "battleEnd" {
		t.Fatalf("got %+v, want battleEnd", b)
	}
	if _, ok := w.fighting["a"]; ok {
		t.Fatal("still fighting after retreating")
	}
}

func TestAttackAndCounterattack(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	join(t, w, newClient("a"))
	infest(w, Pos{1, 0}, Enemy{ID: 1, Class: "Venombulb", Level: 5}, Enemy{ID: 2, Class: "Snarevine", Level: 1})
	w.move("a", "e")

	if w.attack("a", "Spoon", 1) || w.attack("a", "Flamethrower", 99) {
		t.Fatal("attacked with an unknown weapon or enemy")
	}
	vb := enemyClass("Venombulb")
	full := maxHP(5, vb.Pool)
	hit := damage(weapons["Flamethrower"], playerLevel, 5)
	// Its first counterattack erupts; after that it slashes.
	erupt, slash := damage(vb.Attacks[0].Damage, 5, playerLevel), damage(vb.Attacks[1].Damage, 5, playerLevel)
	if erupt == slash {
		t.Fatal("test can't tell the attacks apart")
	}
	w.attack("a", "Flamethrower", 1)
	w.attack("a", "Flamethrower", 1)
	w.attack("a", "Flamethrower", 1)
	e := w.rooms[Pos{1, 0}].Enemies[0]
	if e.HP != full-3*hit || e.Moves != 3 {
		t.Fatalf("enemy %+v, want HP %d after 3 moves", e, full-3*hit)
	}
	if want := playerMaxHP - erupt - 2*slash; w.players["a"].HP != want {
		t.Fatalf("player HP %d, want %d", w.players["a"].HP, want)
	}
}

func TestWinMovesEveryoneIn(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	a, b := newClient("a"), newClient("b")
	join(t, w, a)
	join(t, w, b)
	// a attacks (1,1) from the north and b from the west.
	infest(w, Pos{1, 1}, Enemy{ID: 1, Class: "Leviathorn", Level: 1})
	w.rooms[Pos{1, 1}].Enemies[0].HP = 1
	w.move("a", "e")
	w.move("a", "s")
	w.move("b", "s")
	w.move("b", "e")
	w.commit()
	recvBattle(t, a)
	recvBattle(t, b)

	w.events <- Event{Kind: EventAttack, Client: b, Name: "Weed Eater", Target: 1}
	w.runBatch()
	for _, id := range []string{"a", "b"} {
		pl := w.players[id]
		if pl.Pos != (Pos{1, 1}) {
			t.Fatalf("%s at %v, want moved into the won room", id, pl.Pos)
		}
		if want := int(1 * enemyClass("Leviathorn").Pool); pl.XP != want {
			t.Fatalf("%s has %d XP, want %d", id, pl.XP, want)
		}
	}
	if !w.rooms[Pos{1, 1}].IsClear || w.samples["Leviathorn"] != 1 {
		t.Fatalf("room clear %v, samples %v", w.rooms[Pos{1, 1}].IsClear, w.samples)
	}
	if len(w.fighting) != 0 {
		t.Fatal("still fighting after winning")
	}
	for _, c := range []*Client{a, b} {
		if m := recvBattle(t, c); m.Type != "battleEnd" {
			t.Fatalf("client %s got %+v, want battleEnd", c.PlayerID, m)
		}
	}
}

func TestKnockOutSendsPlayerHome(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	join(t, w, newClient("a"))
	w.move("a", "e")
	infest(w, Pos{2, 0}, Enemy{ID: 1, Class: "Leviathorn", Level: 50})
	w.move("a", "e")
	w.players["a"].HP = 1
	w.players["a"].Status[Bleed] = 4
	w.attack("a", "Laser Sickle", 1)
	pl := w.players["a"]
	if pl.Pos != (Pos{}) || pl.HP != playerMaxHP || pl.Status != (Status{}) {
		t.Fatalf("player %+v, want healed in the center room", *pl)
	}
	if _, ok := w.fighting["a"]; ok {
		t.Fatal("still fighting after being knocked out")
	}
	if len(w.rooms[Pos{2, 0}].Enemies) != 1 {
		t.Fatal("enemy gone")
	}
}

func TestMovingAwayLeavesBattle(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	join(t, w, newClient("a"))
	infest(w, Pos{1, 0}, Enemy{ID: 1, Class: "Snarevine", Level: 1})
	w.move("a", "e")
	if _, ok := w.fighting["a"]; !ok {
		t.Fatal("not fighting")
	}
	w.move("a", "w")
	if _, ok := w.fighting["a"]; ok || w.attack("a", "Weed Eater", 1) {
		t.Fatal("still fighting after moving away")
	}
}

func TestBattleHidesUnexploredRoom(t *testing.T) {
	w := newTestWorld(t, tempDB(t))
	c := newClient("a")
	join(t, w, c)
	infest(w, Pos{1, 0}, Enemy{ID: 1, Class: "Snarevine", Level: 1}, Enemy{ID: 2, Class: "Snarevine", Level: 1})
	w.move("a", "e")
	w.events <- Event{Kind: EventAttack, Client: c, Name: "Weed Eater", Target: 1}
	w.runBatch()
	for len(c.send) > 0 {
		var up struct{ Rooms []roomMsg } // Updates have rooms; battle messages don't.
		recv(t, c, &up)
		if len(up.Rooms) > 0 {
			t.Fatalf("got rooms %+v while the room is still unexplored", up.Rooms)
		}
	}
}

func TestBattlePersistsAcrossRestart(t *testing.T) {
	path := tempDB(t)
	w := newTestWorld(t, path)
	c := newClient("a")
	join(t, w, c)
	infest(w, Pos{1, 0}, Enemy{ID: 1, Class: "Snarevine", Level: 9}, Enemy{ID: 2, Class: "Snarevine", Level: 1})
	w.rooms[Pos{1, 0}].Enemies[1].HP = 1
	w.rooms[Pos{1, 0}].Enemies[0].Status[Sharp] = 2
	w.move("a", "e")
	w.events <- Event{Kind: EventAttack, Client: c, Name: "Weed Eater", Target: 1}
	w.events <- Event{Kind: EventAttack, Client: c, Name: "Weed Eater", Target: 2}
	w.runBatch()
	want, player := w.rooms[Pos{1, 0}].Enemies, *w.players["a"]
	w.store.Close()

	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	_, rooms, _, err := store.LoadWorld()
	if err != nil {
		t.Fatal(err)
	}
	got := rooms[Pos{1, 0}].Enemies
	if len(got) != 1 || got[0] != want[0] || got[0].Moves != 1 || got[0].Status[Sharp] != 2 {
		t.Fatalf("reloaded enemies %+v, want %+v", got, want)
	}
	players, err := store.LoadPlayers()
	if err != nil {
		t.Fatal(err)
	}
	if *players["a"] != player || player.HP == playerMaxHP || player.XP == 0 {
		t.Fatalf("reloaded player %+v, want %+v, hurt and with XP", *players["a"], player)
	}
	samples, err := store.LoadSamples()
	if err != nil || samples["Snarevine"] != 1 {
		t.Fatalf("reloaded samples %v (%v), want one Snarevine", samples, err)
	}
}
