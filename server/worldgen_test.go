package main

import (
	"math"
	"reflect"
	"testing"
)

func TestSameSeedSameWorld(t *testing.T) {
	a, b := generateRooms(42), generateRooms(42)
	if len(a) != len(b) {
		t.Fatalf("%d rooms vs %d", len(a), len(b))
	}
	for p, r := range a {
		if !reflect.DeepEqual(*r, *b[p]) {
			t.Fatalf("room %v differs: %+v vs %+v", p, *r, *b[p])
		}
	}
	c := generateRooms(43)
	same := 0
	for p, r := range a {
		if reflect.DeepEqual(*r, *c[p]) {
			same++
		}
	}
	if same == len(a) {
		t.Fatal("different seeds gave identical worlds")
	}
}

func TestOnlyCenterStartsOnNetworks(t *testing.T) {
	for p, r := range generateRooms(1) {
		want := 0
		if p == (Pos{}) {
			want = 1
		}
		if r.Roads != want || r.Power != want {
			t.Fatalf("room %v roads %d power %d, want %d", p, r.Roads, r.Power, want)
		}
	}
}

func TestWorldShape(t *testing.T) {
	rooms := generateRooms(1)
	for x := -worldRadius - 1; x <= worldRadius+1; x++ {
		for y := -worldRadius - 1; y <= worldRadius+1; y++ {
			if (rooms[Pos{x, y}] != nil) != inWorld(x, y) {
				t.Fatalf("room %d,%d: exists=%v, in world=%v", x, y, rooms[Pos{x, y}] != nil, inWorld(x, y))
			}
		}
	}
}

// meanTemperature averages rooms whose distance from the center, as a
// fraction of the radius, falls in [lo, hi].
func meanTemperature(rooms map[Pos]*Room, lo, hi float64) float64 {
	sum, n := 0, 0
	for p, r := range rooms {
		d := math.Hypot(float64(p.X), float64(p.Y)) / worldRadius
		if d >= lo && d <= hi {
			sum += r.Temperature
			n++
		}
	}
	return float64(sum) / float64(n)
}

func TestTemperature(t *testing.T) {
	for seed := uint64(0); seed < 20; seed++ {
		rooms := generateRooms(seed)
		for p, r := range rooms {
			if r.Temperature < 0 || r.Temperature > 100 {
				t.Fatalf("seed %d room %v: %d°F out of range", seed, p, r.Temperature)
			}
			if math.Hypot(float64(p.X), float64(p.Y)) <= 2 && (r.Temperature < 60 || r.Temperature > 70) {
				t.Fatalf("seed %d room %v near the center: %d°F, want 60-70", seed, p, r.Temperature)
			}
		}
		if m := meanTemperature(rooms, 0.4, 0.6); m >= 32 {
			t.Fatalf("seed %d midpoint ring averages %.0f°F, want freezing", seed, m)
		}
		if m := meanTemperature(rooms, 0.9, 1); m <= 80 {
			t.Fatalf("seed %d rim averages %.0f°F, want desert", seed, m)
		}
	}
}

func TestOreAbundance(t *testing.T) {
	rooms := generateRooms(7)
	sum := 0.0
	for p, r := range rooms {
		if r.Ore < 0 || r.Ore >= 1 {
			t.Fatalf("room %v ore %f out of range", p, r.Ore)
		}
		sum += r.Ore
	}
	// u² for uniform u has mean 1/3.
	if mean := sum / float64(len(rooms)); mean < 0.28 || mean > 0.39 {
		t.Fatalf("mean ore %.3f, want about 1/3", mean)
	}
}

func TestDiscoverablePlacement(t *testing.T) {
	count := map[string]int{}
	for p, r := range generateRooms(3) {
		if p == (Pos{}) && len(r.Discoverables) > 0 {
			t.Fatalf("center room has discoverables %v", r.Discoverables)
		}
		for _, name := range r.Discoverables {
			count[name]++
		}
	}
	if len(count) != len(discoverables) {
		t.Fatalf("placed %d kinds of discoverable, want %d", len(count), len(discoverables))
	}
	for _, d := range discoverables {
		if count[d.Name] != discoverableCopies {
			t.Fatalf("placed %d %s, want %d", count[d.Name], d.Name, discoverableCopies)
		}
	}
}

func TestEnemyPlacement(t *testing.T) {
	for seed := uint64(0); seed < 5; seed++ {
		rooms := generateRooms(seed)
		if len(rooms[Pos{}].Enemies) > 0 {
			t.Fatalf("seed %d: center room has enemies", seed)
		}
		ids := map[int]bool{}
		occupied := 0
		var inner, outer []int // Levels and counts per room near the center and near the rim.
		for p, r := range rooms {
			if len(r.Enemies) > 0 {
				occupied++
			}
			d := math.Hypot(float64(p.X), float64(p.Y)) / worldRadius
			for _, e := range r.Enemies {
				c := enemyClass(e.Class)
				if c == nil || e.Level < 1 || e.Level > maxLevel || e.HP != maxHP(e.Level, c.Pool) || ids[e.ID] {
					t.Fatalf("seed %d room %v: bad enemy %+v", seed, p, e)
				}
				ids[e.ID] = true
				if c.Spawn[zoneOf(d, r.Temperature)] == 0 {
					t.Fatalf("seed %d room %v: %s can't grow in this zone", seed, p, e.Class)
				}
				if d < 0.2 {
					inner = append(inner, e.Level)
				} else if d > 0.9 {
					outer = append(outer, e.Level)
				}
			}
		}
		if occupied*4 < len(rooms)*3 {
			t.Fatalf("seed %d: only %d of %d rooms have enemies, want most", seed, occupied, len(rooms))
		}
		if mean(inner) > 25 || mean(outer) < 85 {
			t.Fatalf("seed %d: mean level %.0f near the center and %.0f near the rim", seed, mean(inner), mean(outer))
		}
		if per := float64(len(outer)) / float64(len(inner)); per < 1 {
			t.Fatalf("seed %d: fewer enemies near the rim than the center", seed)
		}
	}
}

func mean(xs []int) float64 {
	sum := 0
	for _, x := range xs {
		sum += x
	}
	return float64(sum) / float64(len(xs))
}
