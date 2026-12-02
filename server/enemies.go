package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
)

// Status is how many of each status effect are stacked on a combatant, 0 to
// maxStack each. It is stored and sent as a string of digits, one per effect,
// in the order of the constants below.
type Status [8]int

// Status effects: nerfs first, then buffs.
const (
	Poison = iota
	Burn
	Bleed
	Ensnare
	Venom
	Aflame
	Sharp
	Charge
)

const maxStack = 9 // One digit.

func (s Status) String() string {
	b := make([]byte, len(s))
	for i, n := range s {
		b[i] = byte('0' + n)
	}
	return string(b)
}

func parseStatus(str string) (Status, error) {
	var s Status
	if len(str) != len(s) {
		return s, fmt.Errorf("status %q: want %d digits", str, len(s))
	}
	for i := range s {
		if str[i] < '0' || str[i] > '9' {
			return s, fmt.Errorf("status %q: want digits", str)
		}
		s[i] = int(str[i] - '0')
	}
	return s, nil
}

func (s Status) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

func (s *Status) UnmarshalJSON(b []byte) error {
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return err
	}
	var err error
	*s, err = parseStatus(str)
	return err
}

// Enemy is one alien plant in a room. Its max HP follows from its class and level.
type Enemy struct {
	ID     int    `json:"id"` // Unique in the world, so players target the same enemy even as others die.
	Class  string `json:"class"`
	Level  int    `json:"level"`
	HP     int    `json:"hp"`
	Status Status `json:"status"`
	Moves  int    `json:"moves"` // Times it has been attacked, which picks its next scripted counterattack.
}

// Attack is one scripted enemy counterattack.
type Attack struct {
	Name     string
	Damage   float64              // Raw damage, before level disparity.
	Inflicts [Ensnare + 1]float64 // Chance of stacking each nerf on the target.
}

// zone is the part of the world a room is in, which decides what grows there.
type zone int

const (
	zoneInner  zone = iota // The starting area, inside the ice ring.
	zoneIce                // Ice terrain.
	zoneOuter              // Beyond the ice ring.
	zoneDesert             // Desert terrain, near the rim.
	zoneCount
)

// EnemyClass is a kind of alien plant.
type EnemyClass struct {
	Name    string
	Pool    float64            // Health pool: scales max HP and the XP it rewards.
	Spawn   [zoneCount]float64 // Relative chance of growing in each zone.
	Attacks []Attack           // Counterattack n uses Attacks[n]; the last one repeats from then on.
}

// Chances of an attack stacking a nerf.
const (
	lowChance  = 0.15
	midChance  = 0.35
	highChance = 0.6
)

// enemyClasses lists every kind of alien plant.
var enemyClasses = []EnemyClass{
	{
		Name:    "Snarevine",
		Pool:    1.0,
		Spawn:   [zoneCount]float64{zoneInner: 6, zoneIce: 2, zoneOuter: 2, zoneDesert: 1},
		Attacks: []Attack{{Name: "Ensnare", Damage: 4, Inflicts: [4]float64{Ensnare: highChance, Bleed: lowChance}}},
	},
	{
		Name:  "Venombulb",
		Pool:  1.5,
		Spawn: [zoneCount]float64{zoneInner: 4, zoneIce: 2},
		Attacks: []Attack{
			{Name: "Erupt", Damage: 2, Inflicts: [4]float64{Poison: highChance}},
			{Name: "Slash", Damage: 6, Inflicts: [4]float64{Bleed: lowChance}},
		},
	},
	{
		Name:    "Opuntillery",
		Pool:    2.0,
		Spawn:   [zoneCount]float64{zoneInner: 0.5, zoneIce: 6, zoneOuter: 0.5},
		Attacks: []Attack{{Name: "Spines", Damage: 8, Inflicts: [4]float64{Bleed: highChance, Poison: lowChance}}},
	},
	{
		Name:    "Munchiplua",
		Pool:    2.5,
		Spawn:   [zoneCount]float64{zoneOuter: 4, zoneDesert: 2},
		Attacks: []Attack{{Name: "Snap", Damage: 4, Inflicts: [4]float64{Poison: highChance, Bleed: highChance, Ensnare: highChance}}},
	},
	{
		Name:    "Leviathorn",
		Pool:    5.0,
		Spawn:   [zoneCount]float64{zoneOuter: 2, zoneDesert: 1},
		Attacks: []Attack{{Name: "Flail", Damage: 14, Inflicts: [4]float64{Bleed: highChance, Ensnare: highChance}}},
	},
	{
		Name:    "Roastellum",
		Pool:    5.0,
		Spawn:   [zoneCount]float64{zoneDesert: 4},
		Attacks: []Attack{{Name: "Napalm", Damage: 10, Inflicts: [4]float64{Burn: highChance}}},
	},
}

func enemyClass(name string) *EnemyClass {
	for i := range enemyClasses {
		if enemyClasses[i].Name == name {
			return &enemyClasses[i]
		}
	}
	return nil
}

const (
	maxLevel = 99

	baseHP = 100 // Max HP at level 1 with a health pool of 1.

	// Level disparity: damage changes by levelStep per level the attacker is
	// above (or below) the defender, within these bounds.
	levelStep      = 0.02
	minLevelFactor = 0.04
	maxLevelFactor = 2.96

	// vulnerability is how much a defender is hurt by a kind of attack. Every
	// defender takes full damage from everything until vulnerabilities exist.
	vulnerability = 1.0
)

// maxHP is a combatant's total HP: baseHP × √level × health pool, rounded down.
func maxHP(level int, pool float64) int {
	return int(baseHP * math.Sqrt(float64(level)) * pool)
}

// levelFactor scales damage by how many levels the attacker is above the defender.
func levelFactor(attacker, defender int) float64 {
	return max(minLevelFactor, min(maxLevelFactor, 1+levelStep*float64(attacker-defender)))
}

// damage is how much HP an attack with the given raw damage takes, rounded down.
func damage(raw float64, attacker, defender int) int {
	return int(raw * vulnerability * levelFactor(attacker, defender))
}

// World generation of enemies.
const (
	enemiesNearCenter = 0.8 // Average enemies per room near the center, before rounding up or down at random.
	enemiesAtRim      = 4.0 // Average enemies per room at the rim.
	levelJitter       = 2   // Enemy levels vary up to this much either way from the trend.
)

// zoneOf is the zone of a room at distance d from the center (0) to the rim (1).
func zoneOf(d float64, temperature int) zone {
	switch {
	case temperature < 32:
		return zoneIce
	case d < 0.5: // The ice ring sits around the radial midpoint.
		return zoneInner
	case temperature > 80:
		return zoneDesert
	default:
		return zoneOuter
	}
}

// spawnEnemies fills rooms with enemies. Farther out there are more of them,
// at higher levels. IDs are numbered from 1 in the order rooms are given.
func spawnEnemies(rng *rand.Rand, rooms map[Pos]*Room, order []Pos) {
	id := 1
	for _, p := range order {
		r := rooms[p]
		d := math.Hypot(float64(p.X), float64(p.Y)) / worldRadius
		z := zoneOf(d, r.Temperature)
		n := int(lerp(enemiesNearCenter, enemiesAtRim, d) + rng.Float64())
		for range n {
			c := pickClass(rng, z)
			jitter := (rng.Float64()*2 - 1) * levelJitter
			level := max(1, min(maxLevel, int(math.Round(1+(maxLevel-1)*d+jitter))))
			r.Enemies = append(r.Enemies, Enemy{ID: id, Class: c.Name, Level: level, HP: maxHP(level, c.Pool)})
			id++
		}
	}
}

// pickClass picks an enemy class at random, weighted by how common each is in the zone.
func pickClass(rng *rand.Rand, z zone) *EnemyClass {
	total := 0.0
	for _, c := range enemyClasses {
		total += c.Spawn[z]
	}
	x := rng.Float64() * total
	for i := range enemyClasses {
		x -= enemyClasses[i].Spawn[z]
		if x < 0 {
			return &enemyClasses[i]
		}
	}
	return &enemyClasses[0] // Only reached through rounding.
}
