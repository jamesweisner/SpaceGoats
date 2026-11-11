package main

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

// Store persists one world's state to its own SQLite database.
type Store struct {
	db *sql.DB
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

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS avatar (
		id INTEGER PRIMARY KEY,
		x  INTEGER NOT NULL,
		y  INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// LoadAvatar returns the avatar's saved position, or the center room if it has never been saved.
func (s *Store) LoadAvatar(id int) (x, y int, err error) {
	err = s.db.QueryRow(`SELECT x, y FROM avatar WHERE id = ?`, id).Scan(&x, &y)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	return x, y, err
}

// SaveAvatar writes the avatar's position. It runs in a transaction so that
// later batches can add more dirty state to the same commit.
func (s *Store) SaveAvatar(id, x, y int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`INSERT INTO avatar (id, x, y) VALUES (?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET x = excluded.x, y = excluded.y`, id, x, y)
	if err != nil {
		return err
	}
	return tx.Commit()
}
