package main

import (
	"database/sql"
	"errors"
	"fmt"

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
		id TEXT PRIMARY KEY,
		x  INTEGER NOT NULL,
		y  INTEGER NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS rooms (
		x           INTEGER NOT NULL,
		y           INTEGER NOT NULL,
		temperature INTEGER NOT NULL,
		ore         REAL NOT NULL,
		is_clear    INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (x, y)
	)`,
}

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

	rows, err := s.db.Query(`SELECT x, y, temperature, ore, is_clear FROM rooms`)
	if err != nil {
		return 0, nil, false, err
	}
	defer rows.Close()

	rooms = map[Pos]*Room{}
	for rows.Next() {
		var p Pos
		var r Room
		if err := rows.Scan(&p.X, &p.Y, &r.Temperature, &r.Ore, &r.IsClear); err != nil {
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
		_, err := tx.Exec(`INSERT INTO rooms (x, y, temperature, ore, is_clear) VALUES (?, ?, ?, ?, ?)`,
			p.X, p.Y, r.Temperature, r.Ore, r.IsClear)
		if err != nil {
			return fmt.Errorf("%w (delete world.db if an older version of the server created it)", err)
		}
	}
	return tx.Commit()
}

func (s *Store) LoadPlayers() (map[string]Pos, error) {
	rows, err := s.db.Query(`SELECT id, x, y FROM players`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	players := map[string]Pos{}
	for rows.Next() {
		var id string
		var p Pos
		if err := rows.Scan(&id, &p.X, &p.Y); err != nil {
			return nil, err
		}
		players[id] = p
	}
	return players, rows.Err()
}

// Save writes one batch of dirty state in a single transaction.
func (s *Store) Save(players map[string]Pos, cleared []Pos) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for id, p := range players {
		_, err := tx.Exec(`INSERT INTO players (id, x, y) VALUES (?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET x = excluded.x, y = excluded.y`, id, p.X, p.Y)
		if err != nil {
			return err
		}
	}
	for _, p := range cleared {
		if _, err := tx.Exec(`UPDATE rooms SET is_clear = 1 WHERE x = ? AND y = ?`, p.X, p.Y); err != nil {
			return err
		}
	}
	return tx.Commit()
}
