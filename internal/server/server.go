package server

import (
	"net/http"

	"github.com/timothyphi/go-template/internal/db"
)

// Start initialises the mux, registers all routes, and begins listening.
func Start(addr string, database *db.DB) error {
	mux := http.NewServeMux()
	registerRoutes(mux, database)
	return http.ListenAndServe(addr, mux)
}
