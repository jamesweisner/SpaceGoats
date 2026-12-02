package main

import "slices"

// Player is one player's state. Every player has the same max HP and level for now.
type Player struct {
	Pos    Pos
	HP     int
	XP     int
	Status Status
}

const (
	playerMaxHP = 100
	playerLevel = 1
)

func newPlayer() *Player {
	return &Player{HP: playerMaxHP} // In the center room.
}

// weapons is each weapon's raw damage.
var weapons = map[string]float64{
	"Flamethrower": 40,
	"Laser Sickle": 40,
	"Weed Eater":   40,
}

// A battle is fought over a room with enemies. Players join it by trying to
// move into the room, and are in it until they retreat, move away, go
// offline, are knocked out, or win. Battles live only in memory: they are
// just who is fighting where, and the enemies themselves are saved with their room.

// enemyMsg is an enemy as players in its battle see it.
type enemyMsg struct {
	ID     int    `json:"id"`
	Class  string `json:"class"`
	Level  int    `json:"level"`
	HP     int    `json:"hp"`
	MaxHP  int    `json:"maxHp"`
	Status Status `json:"status"`
}

// fighterMsg is a player as others in their battle see them.
type fighterMsg struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Level  int    `json:"level"`
	HP     int    `json:"hp"`
	MaxHP  int    `json:"maxHp"`
	Status Status `json:"status"`
}

// battleMsg is the whole state of one battle, sent to everyone in it whenever it changes.
type battleMsg struct {
	Type    string       `json:"type"`
	X       int          `json:"x"`
	Y       int          `json:"y"`
	Enemies []enemyMsg   `json:"enemies"`
	Players []fighterMsg `json:"players"`
}

// battleEnd tells a player they are no longer in a battle.
var battleEnd = mustMarshal(map[string]string{"type": "battleEnd"})

// joinBattle puts a player in the battle for a room.
func (w *World) joinBattle(id string, p Pos) {
	w.fighting[id] = p
	w.dirtyBattles[p] = true
}

// leaveBattle takes a player out of whatever battle they are in.
func (w *World) leaveBattle(id string) {
	p, ok := w.fighting[id]
	if !ok {
		return
	}
	delete(w.fighting, id)
	w.dirtyBattles[p] = true
	w.leftBattle[id] = true
}

// fighters is everyone in the battle for a room, in a stable order.
func (w *World) fighters(p Pos) []string {
	var ids []string
	for id, q := range w.fighting {
		if q == p {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// attack hits an enemy in the player's battle with a weapon. The enemy
// strikes back in the same turn, even if the hit killed it.
func (w *World) attack(id, weapon string, target int) bool {
	p, ok := w.fighting[id]
	raw, known := weapons[weapon]
	if !ok || !known {
		return false
	}
	r := w.rooms[p]
	i := slices.IndexFunc(r.Enemies, func(e Enemy) bool { return e.ID == target })
	if i < 0 {
		return false // Already defeated, perhaps by another player.
	}
	e := &r.Enemies[i]
	c := enemyClass(e.Class)
	pl := w.players[id]

	e.HP = max(0, e.HP-damage(raw, playerLevel, e.Level))
	counter := c.Attacks[min(e.Moves, len(c.Attacks)-1)]
	e.Moves++
	pl.HP = max(0, pl.HP-damage(counter.Damage, e.Level, playerLevel))
	for s, chance := range counter.Inflicts {
		if w.rng.Float64() < chance {
			pl.Status[s] = min(maxStack, pl.Status[s]+1)
		}
	}
	w.dirtyPlayers[id] = true
	w.dirtyRooms[p] = true
	w.dirtyBattles[p] = true

	if e.HP == 0 {
		w.defeat(p, i)
	}
	if pl.HP == 0 {
		w.knockOut(id)
	}
	if len(r.Enemies) == 0 {
		w.win(p)
	}
	return true
}

// defeat removes a dead enemy from its room. The city gets a biological
// sample of it, and every player in the battle gets XP.
func (w *World) defeat(p Pos, i int) {
	r := w.rooms[p]
	e := r.Enemies[i]
	r.Enemies = slices.Delete(r.Enemies, i, i+1)
	w.samples[e.Class]++
	w.dirtySamples[e.Class] = true
	xp := int(float64(e.Level) * enemyClass(e.Class).Pool)
	for _, id := range w.fighters(p) {
		w.players[id].XP += xp
		w.dirtyPlayers[id] = true
	}
}

// knockOut sends a player with no HP left back to the center room, healed.
func (w *World) knockOut(id string) {
	w.leaveBattle(id)
	pl := w.players[id]
	*pl = Player{XP: pl.XP, HP: playerMaxHP}
	w.dirtyPlayers[id] = true
	w.changed[id] = true
}

// win ends a battle with no enemies left by moving everyone in it into the room.
func (w *World) win(p Pos) {
	for _, id := range w.fighters(p) {
		w.leaveBattle(id)
		w.players[id].Pos = p
		w.dirtyPlayers[id] = true
		w.changed[id] = true
	}
	w.clear(p)
}

func (w *World) battleMsg(p Pos) battleMsg {
	msg := battleMsg{Type: "battle", X: p.X, Y: p.Y, Enemies: []enemyMsg{}, Players: []fighterMsg{}}
	for _, e := range w.rooms[p].Enemies {
		msg.Enemies = append(msg.Enemies, enemyMsg{ID: e.ID, Class: e.Class, Level: e.Level,
			HP: e.HP, MaxHP: maxHP(e.Level, enemyClass(e.Class).Pool), Status: e.Status})
	}
	for _, id := range w.fighters(p) {
		pl := w.players[id]
		msg.Players = append(msg.Players, fighterMsg{ID: id, Name: playerName(id), Level: playerLevel,
			HP: pl.HP, MaxHP: playerMaxHP, Status: pl.Status})
	}
	return msg
}

// playerName is what other players call a player until players have names.
func playerName(id string) string {
	return "Player " + id[:min(4, len(id))]
}

// sampleMsg is how many biological samples of one enemy class the city holds.
type sampleMsg struct {
	Class string `json:"class"`
	Count int    `json:"count"`
}

// sampleCounts is every enemy class with how many samples of it the city holds.
func (w *World) sampleCounts() []sampleMsg {
	msgs := make([]sampleMsg, len(enemyClasses))
	for i, c := range enemyClasses {
		msgs[i] = sampleMsg{Class: c.Name, Count: w.samples[c.Name]}
	}
	return msgs
}
