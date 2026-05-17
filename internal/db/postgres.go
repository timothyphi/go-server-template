package db

import (
	"fmt"
	"os"
)

// PostgresConnString builds a Postgres connection URL from environment variables.
//
// Required:
//   - POSTGRES_USER
//   - POSTGRES_PASSWORD
//   - POSTGRES_DB
//
// Optional:
//   - POSTGRES_HOST (default: "localhost")
//   - POSTGRES_PORT (default: "5432")
func PostgresConnString() (string, error) {

	user := os.Getenv("POSTGRES_USER")
	if user == "" {
		return "", fmt.Errorf("db: POSTGRES_USER environment variable is not set")
	}

	password := os.Getenv("POSTGRES_PASSWORD")
	if password == "" {
		return "", fmt.Errorf("db: POSTGRES_PASSWORD environment variable is not set")
	}

	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		return "", fmt.Errorf("db: POSTGRES_DB environment variable is not set")
	}

	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		host = "localhost"
	}

	port := os.Getenv("POSTGRES_PORT")
	if port == "" {
		port = "5432"
	}

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, password, host, port, dbName), nil
}
