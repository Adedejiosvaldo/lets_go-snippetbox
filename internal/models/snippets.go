package models

import (
	"database/sql"
	"errors"
	"time"
)

// Define the snippet type
type Snippet struct {
	ID      int
	Title   string
	Content string
	Created time.Time
	Expires time.Time
}

// direct connection to the db for the snippet so we can directly manipulate the snippet db
type SnippetModel struct {
	DB *sql.DB
}

// Insert snippet into db
func (snippet *SnippetModel) Insert(title string, content string, expires int) (int, error) {
	// SQL Statement
	statement := `INSERT INTO snippets (title, content, created, expires)
	VALUES(?, ?, UTC_TIMESTAMP(), DATE_ADD(UTC_TIMESTAMP(), INTERVAL ? DAY ))
	`

	// result returns two - lastInsertId (id in the db), rowsAffected (numbers of rows )
	result, err := snippet.DB.Exec(statement, title, content, expires)
	if err != nil {
		return 0, err
	}
	// get the last inserted id
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (snippet *SnippetModel) Get(id int) (Snippet, error) {
	stmt := `SELECT id, title, content, created, expires FROM snippets
    WHERE expires > UTC_TIMESTAMP() AND id = ?`

	row := snippet.DB.QueryRow(stmt, id)
	var s Snippet

	err := row.Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Snippet{}, ErrNoRecord
		} else {
			return Snippet{}, err
		}
	}

	return s, nil
}

func (snippet *SnippetModel) Letest() ([]Snippet, error) {
	return nil, nil
}
