package cmd

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/timothyphi/go-template/internal/db"
	"github.com/timothyphi/go-template/internal/server"
)

func runServe(args []string, queryFS embed.FS) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)

	port := fs.String("port", "8080", "port to listen on")
	host := fs.String("host", "localhost", "host to bind to")

	if err := fs.Parse(args); err != nil {
		return err
	}

	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		return fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	database, err := db.New(context.Background(), connString, queryFS)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer database.Close()

	addr := fmt.Sprintf("%s:%s", *host, *port)
	log.Printf("starting server on http://%s", addr)

	return server.Start(addr, database)
}
