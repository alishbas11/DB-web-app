package main

import "log"

type Note struct {
	ID      int
	Title   string
	Content string
}

func CreateNote(title, content string) {
	query := `INSERT INTO notes (title, content) VALUES (?, ?)`
	_, err := db.Exec(query, title, content)
	if err != nil {
		log.Fatal(err)
	}
}

func GetNotes() ([]Note, error) {
	rows, err := db.Query("SELECT id, title, content FROM notes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var note Note
		err = rows.Scan(&note.ID, &note.Title, &note.Content)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, nil
}

func DeleteNote(id int) {
	query := `DELETE FROM notes WHERE id = ?`
	_, err := db.Exec(query, id)
	if err != nil {
		log.Fatal(err)
	}
}