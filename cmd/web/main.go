package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
)

type application struct {
	logger *slog.Logger
}

func main() {
	// getting conf from flag cli
	addr := flag.String("addr", ":4000", "HTTP network address")
	// parsing it to use it
	flag.Parse()

	// adding logger
	logger := slog.New((slog.NewTextHandler(os.Stdout, nil)))

	//
	app := &application{
		logger: logger,
	}

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux := http.NewServeMux()

	// File server for static files. Stripes prefix before serving files.
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /snippet/view", app.snippetView)
	mux.HandleFunc("GET /snippet/create", app.snippetCreate)
	mux.HandleFunc("POST /snippet/create", app.snippetCreatePost)
	logger.Info("starting server", "addr", *addr)

	err := http.ListenAndServe(*addr, mux)
	logger.Error(err.Error())
	os.Exit(1)

}
