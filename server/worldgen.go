package main

import (
	"math"
	"math/rand/v2"
)

// Room is one room's state. Temperature and Ore are hidden from players
// until the room is cleared.
type Room struct {
	Temperature int     // °F, 0 to 100.
	Ore         float64 // Ore abundance, 0 to 1 in unspecified units.
	IsClear     bool
	Roads       int // Road quality, 0 (none) to networkMax[Roads]. Only the center room starts with roads.
	Power       int // Power grid, 0 (disconnected) to networkMax[Power]. Only the center room starts with power.
	// Names of the discoverables in the room that nobody has collected yet. A
	// room may hold several, including several of the same one.
	Discoverables []string
	// Alien plants in the room. Players can't enter until every one is defeated.
	Enemies []Enemy
}

// level points at the room's level in a network.
func (r *Room) level(n Network) *int {
	if n == Power {
		return &r.Power
	}
	return &r.Roads
}

const (
	noiseCell     = 6  // Rooms between temperature noise lattice points. Larger means bigger regions.
	noiseAmpAtRim = 15 // Max °F of noise at the rim. It shrinks to 0 at the center.
)

func inWorld(x, y int) bool {
	return x*x+y*y <= worldRadius*worldRadius
}

// generateRooms creates every room in the world. The same seed always gives the same rooms.
func generateRooms(seed uint64) map[Pos]*Room {
	rng := rand.New(rand.NewPCG(seed, 0))
	noise := newValueNoise(rng, noiseCell)

	rooms := map[Pos]*Room{}
	var outer []Pos // Every room but the center, in a fixed order so the seed alone decides where discoverables and enemies go.
	for y := -worldRadius; y <= worldRadius; y++ {
		for x := -worldRadius; x <= worldRadius; x++ {
			if !inWorld(x, y) {
				continue
			}
			r := math.Hypot(float64(x), float64(y)) / worldRadius
			t := baseTemperature(r) + noiseAmpAtRim*r*noise.at(x, y)
			u := rng.Float64()
			rooms[Pos{x, y}] = &Room{
				Temperature: max(0, min(100, int(math.Round(t)))),
				Ore:         u * u, // Skews low: mean 1/3, and only 1 in 8 rooms is above 0.75.
			}
			if x != 0 || y != 0 {
				outer = append(outer, Pos{x, y})
			}
		}
	}
	// Discoverables go in random rooms outside the center, so players find them by exploring.
	for _, d := range discoverables {
		for range discoverableCopies {
			r := rooms[outer[rng.IntN(len(outer))]]
			r.Discoverables = append(r.Discoverables, d.Name)
		}
	}
	// Enemies grow everywhere but the center, where players start.
	spawnEnemies(rng, rooms, outer)
	// The one road network and the one power grid grow outward from the center room.
	rooms[Pos{}].Roads = 1
	rooms[Pos{}].Power = 1
	return rooms
}

// baseTemperature is the climate before noise, by distance from the center
// (0) to the rim (1): moderate at the center, coldest at the midpoint,
// hottest at the rim.
func baseTemperature(r float64) float64 {
	if r <= 0.5 {
		return lerp(65, 20, smoothstep(r/0.5))
	}
	return lerp(20, 90, smoothstep((r-0.5)/0.5))
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func smoothstep(t float64) float64 { return t * t * (3 - 2*t) }

// valueNoise is smooth 2D noise in [-1, 1]: random values on a coarse
// lattice, smoothly interpolated between lattice points, so neighboring
// rooms get similar values.
type valueNoise struct {
	cell   int
	origin int // Lattice index of grid[0][0].
	grid   [][]float64
}

func newValueNoise(rng *rand.Rand, cell int) *valueNoise {
	origin := floorDiv(-worldRadius, cell)
	n := floorDiv(worldRadius, cell) - origin + 2
	grid := make([][]float64, n)
	for i := range grid {
		grid[i] = make([]float64, n)
		for j := range grid[i] {
			grid[i][j] = rng.Float64()*2 - 1
		}
	}
	return &valueNoise{cell: cell, origin: origin, grid: grid}
}

func (v *valueNoise) at(x, y int) float64 {
	gx := float64(x)/float64(v.cell) - float64(v.origin)
	gy := float64(y)/float64(v.cell) - float64(v.origin)
	i, j := int(gx), int(gy)
	tx, ty := smoothstep(gx-float64(i)), smoothstep(gy-float64(j))
	top := lerp(v.grid[j][i], v.grid[j][i+1], tx)
	bottom := lerp(v.grid[j+1][i], v.grid[j+1][i+1], tx)
	return lerp(top, bottom, ty)
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
