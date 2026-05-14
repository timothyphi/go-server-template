-- Example query: fetch a single row by ID.
-- Usage: db.QueryFile(ctx, "example.sql", id)
SELECT id
FROM example
WHERE id = $1
