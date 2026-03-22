package main

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite" // ✅ Pure Go SQLite (no CGO)
)

type Note struct {
	ID    int64
	Title string
	Body  string
}

type Store struct {
	conn *sql.DB
}

// Initialize database and table
func (s *Store) Init() error {
	var err error

	s.conn, err = sql.Open("sqlite", "./notes.db") // ✅ correct driver
	if err != nil {
		return err
	}

	createTableStmt := `
	CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY,
		title TEXT NOT NULL,
		body TEXT NOT NULL
	);`

	if _, err := s.conn.Exec(createTableStmt); err != nil {
		return err
	}

	return nil
}

// Fetch all notes
func (s *Store) GetNotes() ([]Note, error) {
	rows, err := s.conn.Query("SELECT id, title, body FROM notes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note

	for rows.Next() {
		var note Note

		// ✅ Proper error handling
		if err := rows.Scan(&note.ID, &note.Title, &note.Body); err != nil {
			return nil, err
		}

		notes = append(notes, note)
	}

	return notes, nil
}

// Insert or update note
func (s *Store) SaveNote(note Note) error {

	// Generate ID if new note
	if note.ID == 0 {
		note.ID = time.Now().UTC().UnixNano()
	}

	query := `
	INSERT INTO notes (id, title, body)
	VALUES (?, ?, ?)
	ON CONFLICT(id)
	DO UPDATE SET title = excluded.title, body = excluded.body;
	`

	_, err := s.conn.Exec(query, note.ID, note.Title, note.Body)
	return err
}