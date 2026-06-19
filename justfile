# BindX development commands
# Run `just --list` to see available commands.
dev:
    watchexec -r -d 1000ms -e go,yaml -- go run cmd/main.go start -c ./config.yaml
build:
    go build -ldflags="-s -w" -o build/bindx cmd/main.go 
    # go build ./...
start:
    build/bindx -c ./config.yaml
# Run all tests
test:
    go test ./... -count=1

# Run vet
vet:
    go vet ./...

# Generate a new migration from schema changes
gen-migrations name="" :
    atlas migrate diff {{ name }} \
        --to file://pkg/db/schema.sql \
        --dev-url "sqlite://dev?mode=memory" \
        --dir file://pkg/db/migrate/migrations

# Regenerate sqlc code
gen-sqlc:
    sqlc generate

gen-db: gen-sqlc gen-migrations