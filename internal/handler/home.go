package handler

import (
	"log"
	"net/http"
)

// StaticFiles returns the http.FileSystem for embedded static assets.
// Call Init before using this.
func StaticFiles() http.FileSystem {
	return staticFiles
}

// HomeData holds the data passed to the home template.
type HomeData struct {
	Title   string
	Message string
}

// ExamplePartial renders a bare HTML fragment for the /partials/example HTMX endpoint.
// It intentionally does NOT wrap with base.html, so the browser receives only the
// inner fragment — no <head>, no scripts, no duplicate asset fetches.
func ExamplePartial(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := templates.ExecuteTemplate(w, "partials/example.html", nil); err != nil {
		log.Printf("ExamplePartial: template error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

// Home renders the home page.
func Home(w http.ResponseWriter, r *http.Request) {
	data := HomeData{
		Title:   "Go Template",
		Message: "Welcome! Edit assets/templates/home.html to get started.",
	}

	if err := templates.ExecuteTemplate(w, "home.html", data); err != nil {
		log.Printf("Home: template error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
