# Gist - simple publishing service

### Tech stack

- go, chi, cobra, charmbracelet/log, sqlite, sqlx

### Workflow

- implement feature
- run `go build -o gist ./cmd/server`
- run `go fmt ./...`

### Tests

- do not test http services
- do not test db operations
