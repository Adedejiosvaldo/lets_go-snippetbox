package models

import (
	"database/sql"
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

func (snippet *SnippetModel) Insert(title string, content string, expires int) (int, error) {
	return 0, nil
}

func (snippet *SnippetModel) Get() (Snippet, error) {
	return Snippet{}, nil
}

func (snippet *SnippetModel) Letest() ([]Snippet, error) {
	return nil, nil
}
