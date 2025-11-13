package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")

	files := []string{"./ui/html/pages/home.tmpl", "./ui/html/pages/base.tmpl", "./ui/html/pages/partials/nav.tmpl"}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// err = ts.Execute(w,"base", nil)

	// ExecuteTemplate
	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	// w.Header().Set("Content-Type", "application/json")

	// w.Header().Set("Cache-Control", "public, max-age=31536000")
	// w.Write([]byte(`{"location":"Home"}`))
}

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}

	msg := fmt.Sprintf("Display a snippet with ID %d", id)
	w.Write([]byte(msg))
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create a new snippet"))
}

func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Create a new snippet"))
}
