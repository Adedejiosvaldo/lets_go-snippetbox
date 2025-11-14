package main

import (
	"database/sql"
	"flag"
	"log/slog"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"snippetbox.adedejiosvaldo.com/internal/models"
)

type application struct {
	logger   *slog.Logger
	snippets *models.SnippetModel
}

func main() {
	// getting conf from flag cli
	addr := flag.String("addr", ":4000", "HTTP network address")
	// parsing it to use it

	dns := flag.String("dsn", "web:pass@/snippetbox?parseTime=true", "SQL data source")

	flag.Parse()

	// adding logger
	logger := slog.New((slog.NewTextHandler(os.Stdout, nil)))

	db, err := openDB(*dns)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	// close the connection right before the main app closes
	defer db.Close()

	//
	app := &application{
		logger:   logger,
		snippets: &models.SnippetModel{DB: db},
	}

	logger.Info("starting server", "addr", *addr)

	err = http.ListenAndServe(*addr, app.routes())
	logger.Error(err.Error())
	os.Exit(1)

}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)

	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil

}
