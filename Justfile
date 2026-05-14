# Justfile — common dev tasks
# Requires: https://github.com/casey/just

bin := "app"

# List available recipes
default:
    @just --list

# Run the development server
serve:
    go run . serve

# Run the server on a custom port
serve-port port:
    go run . serve -port {{port}}

# Build a production binary
build:
    go build -o {{bin}} .

# Run all tests
test:
    go test ./...

# Run tests with verbose output
test-v:
    go test -v ./...

# Format all Go source files
fmt:
    gofmt -w .

# Run go vet
vet:
    go vet ./...

# Tidy go modules
tidy:
    go mod tidy

# Run fmt, vet, and test together (good pre-commit check)
check: fmt vet test

# Remove the built binary
clean:
    rm -f {{bin}}

# Run a migration (direction: up | down)
migrate direction="up":
    go run . migrate -direction {{direction}}

# ── Docker ───────────────────────────────────────────────────────────────────

# Start the dev environment (app + db) with hot reload
up:
    docker compose up

# Start in the background
up-detached:
    docker compose up -d

# Stop and remove containers
down:
    docker compose down

# Rebuild the app image and start (use after changing go.mod or Dockerfile)
rebuild:
    docker compose up --build

# Stream logs from all services
logs:
    docker compose logs -f

# Stream logs from the app only
logs-app:
    docker compose logs -f app

# Open a psql shell in the running db container
db-shell:
    docker compose exec db psql -U $POSTGRES_USER -d $POSTGRES_DB

# Remove containers, volumes (wipes the database), and orphans
reset:
    docker compose down -v --remove-orphans
