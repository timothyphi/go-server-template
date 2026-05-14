package db

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB wraps a pgxpool.Pool and the embedded query filesystem.
type DB struct {
	pool     *pgxpool.Pool
	queryFS  embed.FS
}

// New creates a new DB, connects to Postgres using connString, and stores
// the embedded query filesystem for use in QueryFile/ExecFile.
func New(ctx context.Context, connString string, queryFS embed.FS) (*DB, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("db: failed to create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("db: failed to ping database: %w", err)
	}

	return &DB{pool: pool, queryFS: queryFS}, nil
}

// Close releases all connections in the pool.
func (db *DB) Close() {
	db.pool.Close()
}

// QueryFile reads the named SQL file from the embedded filesystem and
// executes it as a query, returning the resulting rows.
// name is relative to the database/queries directory, e.g. "example.sql".
func (db *DB) QueryFile(ctx context.Context, name string, args ...any) (pgx.Rows, error) {
	sql, err := db.loadQuery(name)
	if err != nil {
		return nil, err
	}
	return db.pool.Query(ctx, sql, args...)
}

// ExecFile reads the named SQL file from the embedded filesystem and
// executes it as a statement (INSERT, UPDATE, DELETE, etc.).
// name is relative to the database/queries directory, e.g. "example.sql".
func (db *DB) ExecFile(ctx context.Context, name string, args ...any) (pgconn.CommandTag, error) {
	sql, err := db.loadQuery(name)
	if err != nil {
		return pgconn.CommandTag{}, err
	}
	return db.pool.Exec(ctx, sql, args...)
}

// QueryRowFile reads the named SQL file from the embedded filesystem and
// executes it as a query expected to return at most one row.
// name is relative to the database/queries directory, e.g. "example.sql".
func (db *DB) QueryRowFile(ctx context.Context, name string, args ...any) (pgx.Row, error) {
	sql, err := db.loadQuery(name)
	if err != nil {
		return nil, err
	}
	return db.pool.QueryRow(ctx, sql, args...), nil
}

func (db *DB) loadQuery(name string) (string, error) {
	path := "database/queries/" + name
	data, err := db.queryFS.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("db: failed to load query file %q: %w", path, err)
	}
	return string(data), nil
}
