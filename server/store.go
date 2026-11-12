package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

// Store persists one world's state to its own SQLite database.
type Store struct {
	db *sql.DB
}

var schema = []string{
	`CREATE TABLE IF NOT EXISTS players (
		id TEXT PRIMARY KEY,
		x  INTEGER NOT NULL,
		y  INTEGER NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS rooms (
		x        INTEGER NOT NULL,
		y        INTEGER NOT NULL,
		is_clear INTEGER NOT NULL DEFAULT 0,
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

func (s *Store) LoadClearedRooms() (map[Pos]bool, error) {
	rows, err := s.db.Query(`SELECT x, y FROM rooms WHERE is_clear`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cleared := map[Pos]bool{}
	for rows.Next() {
		var p Pos
		if err := rows.Scan(&p.X, &p.Y); err != nil {
			return nil, err
		}
		cleared[p] = true
	}
	return cleared, rows.Err()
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
		_, err := tx.Exec(`INSERT INTO rooms (x, y, is_clear) VALUES (?, ?, 1)
			ON CONFLICT(x, y) DO UPDATE SET is_clear = 1`, p.X, p.Y)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
