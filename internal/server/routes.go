package server

import (
	"net/http"

	"github.com/timothyphi/go-template/internal/db"
	"github.com/timothyphi/go-template/internal/handler"
	"github.com/timothyphi/go-template/internal/middleware"
)

func registerRoutes(mux *http.ServeMux, database *db.DB) {
	// Static files — served from the embedded FS defined in handler package.
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(handler.StaticFiles())))

	// Pages
	mux.Handle("GET /", middleware.Logger(http.HandlerFunc(handler.Home)))

	// Example HTMX partial endpoint — returns an HTML fragment, no full-page reload.
	mux.Handle("GET /partials/example", middleware.Logger(http.HandlerFunc(handler.ExamplePartial)))
}
