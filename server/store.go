package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// Store persists one world's state to its own SQLite database.
type Store struct {
	db *sql.DB
}

var schema = []string{
	`CREATE TABLE IF NOT EXISTS world (
		id   INTEGER PRIMARY KEY CHECK (id = 1),
		seed INTEGER NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS players (
		id     TEXT PRIMARY KEY,
		x      INTEGER NOT NULL,
		y      INTEGER NOT NULL,
		hp     INTEGER NOT NULL,
		xp     INTEGER NOT NULL,
		status TEXT NOT NULL -- One digit per status effect: how many are stacked.
	)`,
	`CREATE TABLE IF NOT EXISTS rooms (
		x           INTEGER NOT NULL,
		y           INTEGER NOT NULL,
		temperature INTEGER NOT NULL,
		ore         REAL NOT NULL,
		is_clear    INTEGER NOT NULL DEFAULT 0,
		roads       INTEGER NOT NULL DEFAULT 0,
		power       INTEGER NOT NULL DEFAULT 0,
		discoverables TEXT NOT NULL, -- JSON array of the names not yet collected.
		enemies     TEXT NOT NULL, -- JSON array of the enemies not yet defeated.
		PRIMARY KEY (x, y)
	)`,
	// How many of each discoverable players have collected in this world.
	`CREATE TABLE IF NOT EXISTS discovered (
		name  TEXT PRIMARY KEY,
		found INTEGER NOT NULL
	)`,
	// How many biological samples of each enemy class the city holds.
	`CREATE TABLE IF NOT EXISTS samples (
		class TEXT PRIMARY KEY,
		count INTEGER NOT NULL
	)`,
	// Construction jobs in progress, one per network ("roads" or "power") per
	// room, with when each started and finishes (Unix milliseconds).
	`CREATE TABLE IF NOT EXISTS constructions (
		x          INTEGER NOT NULL,
		y          INTEGER NOT NULL,
		network    TEXT NOT NULL,
		started_at INTEGER NOT NULL,
		done_at    INTEGER NOT NULL,
		PRIMARY KEY (x, y, network)
	)`,
}

const staleDB = "delete world.db if an older version of the server created it"

func OpenStore(path string) (*Store, error) {
	// Pragmas in the DSN are applied to every connection the pool opens.
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// Only the game thread writes, so one connection is all we need.
	db.SetMaxOpenConns(1)

	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// LoadWorld returns the world's seed and rooms. ok is false if the world
// has not been generated yet.
func (s *Store) LoadWorld() (seed uint64, rooms map[Pos]*Room, ok bool, err error) {
	var stored int64
	err = s.db.QueryRow(`SELECT seed FROM world WHERE id = 1`).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, false, nil
	}
	if err != nil {
		return 0, nil, false, err
	}

	rows, err := s.db.Query(`SELECT x, y, temperature, ore, is_clear, roads, power, discoverables, enemies FROM rooms`)
	if err != nil {
		return 0, nil, false, fmt.Errorf("%w (%s)", err, staleDB)
	}
	defer rows.Close()

	rooms = map[Pos]*Room{}
	for rows.Next() {
		var p Pos
		var r Room
		var found, enemies string
		if err := rows.Scan(&p.X, &p.Y, &r.Temperature, &r.Ore, &r.IsClear, &r.Roads, &r.Power, &found, &enemies); err != nil {
			return 0, nil, false, err
		}
		if err := json.Unmarshal([]byte(found), &r.Discoverables); err != nil {
			return 0, nil, false, err
		}
		if err := json.Unmarshal([]byte(enemies), &r.Enemies); err != nil {
			return 0, nil, false, err
		}
		rooms[p] = &r
	}
	return uint64(stored), rooms, true, rows.Err()
}

// CreateWorld saves a newly generated world in one transaction.
func (s *Store) CreateWorld(seed uint64, rooms map[Pos]*Room) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// SQLite integers are signed; the seed's bits round-trip through int64 unchanged.
	if _, err := tx.Exec(`INSERT INTO world (id, seed) VALUES (1, ?)`, int64(seed)); err != nil {
		return err
	}
	for p, r := range rooms {
		_, err := tx.Exec(`INSERT INTO rooms (x, y, temperature, ore, is_clear, roads, power, discoverables, enemies)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.X, p.Y, r.Temperature, r.Ore, r.IsClear, r.Roads, r.Power,
			string(mustMarshal(r.Discoverables)), string(mustMarshal(r.Enemies)))
		if err != nil {
			return fmt.Errorf("%w (%s)", err, staleDB)
		}
	}
	return tx.Commit()
}

func (s *Store) LoadPlayers() (map[string]*Player, error) {
	rows, err := s.db.Query(`SELECT id, x, y, hp, xp, status FROM players`)
	if err != nil {
		return nil, fmt.Errorf("%w (%s)", err, staleDB)
	}
	defer rows.Close()

	players := map[string]*Player{}
	for rows.Next() {
		var id, status string
		var p Player
		if err := rows.Scan(&id, &p.Pos.X, &p.Pos.Y, &p.HP, &p.XP, &status); err != nil {
			return nil, err
		}
		if p.Status, err = parseStatus(status); err != nil {
			return nil, err
		}
		players[id] = &p
	}
	return players, rows.Err()
}

// LoadDiscovered returns how many of each discoverable players have collected.
func (s *Store) LoadDiscovered() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT name, found FROM discovered`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	discovered := map[string]int{}
	for rows.Next() {
		var name string
		var found int
		if err := rows.Scan(&name, &found); err != nil {
			return nil, err
		}
		discovered[name] = found
	}
	return discovered, rows.Err()
}

// LoadSamples returns how many biological samples of each enemy class the city holds.
func (s *Store) LoadSamples() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT class, count FROM samples`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	samples := map[string]int{}
	for rows.Next() {
		var class string
		var count int
		if err := rows.Scan(&class, &count); err != nil {
			return nil, err
		}
		samples[class] = count
	}
	return samples, rows.Err()
}

// LoadConstructions returns when each construction job started and finishes.
func (s *Store) LoadConstructions() (map[job]construction, error) {
	rows, err := s.db.Query(`SELECT x, y, network, started_at, done_at FROM constructions`)
	if err != nil {
		return nil, fmt.Errorf("%w (%s)", err, staleDB)
	}
	defer rows.Close()

	jobs := map[job]construction{}
	for rows.Next() {
		var j job
		var startedAt, doneAt int64
		if err := rows.Scan(&j.Pos.X, &j.Pos.Y, &j.Network, &startedAt, &doneAt); err != nil {
			return nil, err
		}
		jobs[j] = construction{time.UnixMilli(startedAt), time.UnixMilli(doneAt)}
	}
	return jobs, rows.Err()
}

// Save writes one batch of dirty state in a single transaction. A zero
// construction means there is no job, so its row is deleted. discovered and
// samples hold only the counts that changed.
func (s *Store) Save(players map[string]Player, rooms map[Pos]Room, constructions map[job]construction, discovered, samples map[string]int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for id, p := range players {
		_, err := tx.Exec(`INSERT INTO players (id, x, y, hp, xp, status) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET x = excluded.x, y = excluded.y,
				hp = excluded.hp, xp = excluded.xp, status = excluded.status`,
			id, p.Pos.X, p.Pos.Y, p.HP, p.XP, p.Status.String())
		if err != nil {
			return err
		}
	}
	for p, r := range rooms {
		_, err := tx.Exec(`UPDATE rooms SET is_clear = ?, roads = ?, power = ?, discoverables = ?, enemies = ? WHERE x = ? AND y = ?`,
			r.IsClear, r.Roads, r.Power, string(mustMarshal(r.Discoverables)), string(mustMarshal(r.Enemies)), p.X, p.Y)
		if err != nil {
			return err
		}
	}
	for name, found := range discovered {
		_, err := tx.Exec(`INSERT INTO discovered (name, found) VALUES (?, ?)
			ON CONFLICT(name) DO UPDATE SET found = excluded.found`, name, found)
		if err != nil {
			return err
		}
	}
	for class, count := range samples {
		_, err := tx.Exec(`INSERT INTO samples (class, count) VALUES (?, ?)
			ON CONFLICT(class) DO UPDATE SET count = excluded.count`, class, count)
		if err != nil {
			return err
		}
	}
	for j, c := range constructions {
		var err error
		if c.DoneAt.IsZero() {
			_, err = tx.Exec(`DELETE FROM constructions WHERE x = ? AND y = ? AND network = ?`,
				j.Pos.X, j.Pos.Y, j.Network)
		} else {
			_, err = tx.Exec(`INSERT OR REPLACE INTO constructions (x, y, network, started_at, done_at)
				VALUES (?, ?, ?, ?, ?)`, j.Pos.X, j.Pos.Y, j.Network, c.StartedAt.UnixMilli(), c.DoneAt.UnixMilli())
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
