# AGENTS.md - Developer Guidelines for GroceryGoApi

## Project Overview

This is a Go-based REST API project using the Echo framework and pgx for PostgreSQL database connectivity. The project follows a layered architecture with clear separation between presentation, infrastructure, and persistence layers.

## Build & Run Commands

### Build
```bash
go build -o bin/server ./cmd/main.go
```

### Run
```bash
go run ./cmd/main.go
```

The server runs on port 1324 by default.

### Test
```bash
# Run all tests
go test ./...

# Run a single test
go test -run TestName ./path/to/package

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...
```

### Linting & Formatting
```bash
# Format code (go fmt)
go fmt ./...

# Run go vet
go vet ./...

# Install and run golangci-lint (if configured)
golangci-lint run

# Check for unused dependencies
go mod tidy
```

### Database
```bash
# Generate SQLC code (if using sqlc)
sqlc generate
```

## Code Style Guidelines

### General Principles
- Write clean, readable, and maintainable code
- Follow Go idioms and conventions (effective Go)
- Keep functions small and focused on a single responsibility

### Naming Conventions

**Packages:**
- Use lowercase, short names (e.g., `infrastructure`, `persistence`, `helpers`)
- Avoid underscores or mixedCase

**Interfaces:**
- Use `I` prefix for interfaces (e.g., `ISupermarketClient`, `IController`)
- Keep interface methods focused and minimal

**Types & Structs:**
- Use PascalCase for types, structs, and exported fields
- Use camelCase for unexported fields and local variables

**Functions:**
- Use descriptive, verb-based names
- Use descriptive receiver names (e.g., `receiver`, `controller`, `service`) - NEVER use single letter names like `c`, `s`, `r`

**Variables:**
- Always use full, descriptive names (e.g., `productName`, `searchTerm`, `maxQuantity`)
- NEVER use single letter variable names (e.g., `i`, `j`, `k`, `n`, `s`, `c`)
- Loop iterators should be descriptive (e.g., `index`, `productIndex`) or use `for i := range` syntax when index is needed

### Import Organization

Group imports in the following order with a blank line between groups:
1. Standard library packages
2. External/third-party packages
3. Internal project packages

```go
import (
    "encoding/json"
    "io"
    "net/http"
    "sync"
    "time"

    "github.com/labstack/echo/v5"

    "GroceryGoApi/cmd/infrastructure"
    "GroceryGoApi/cmd/infrastructure/models/common"
)
```

### Code Formatting
- Use `gofmt` or an IDE with Go formatting support
- Keep lines under 100 characters when practical
- Use tabs for indentation (Go standard)

### Type Usage
- Use explicit types for public APIs
- Use generics where appropriate for reusable utility functions
- Prefer struct composition over deep inheritance
- Use interfaces to define contracts, not abstractions

### Error Handling
- Handle errors explicitly, don't ignore them with `_`
- Return meaningful error messages
- Use the `error` type for error returns
- For fatal errors, consider using `log.Fatal` or `log.Fatalf`
- For recoverable errors, return error values

### Logging
- Use the standard `log` package for structured logging
- Use `server.Logger` from Echo for HTTP server logging
- Keep log messages concise and informative
- Include relevant context in log messages

### Testing
- Write tests using Go's built-in testing package (`testing`)
- Test files should be named `*_test.go`
- Use table-driven tests when testing multiple cases
- Follow naming convention: `Test<FunctionName>_<Scenario>`

### Project Structure
```
cmd/
├── application/     # Application logic layer
├── helpers/         # Utility functions
├── infrastructure/  # External service clients, models
│   └── models/      # Data models
├── persistence/     # Database layer (sqlc-generated)
├── presentation/    # HTTP handlers/controllers
│   └── controllers/ # Echo controllers
└── main.go          # Entry point
```

### Concurrency
- Use goroutines for concurrent operations
- Use channels for communication between goroutines
- Always handle channel closure properly
- Use `sync.WaitGroup` for waiting on multiple goroutines

### Database
- Use parameterized queries to prevent SQL injection
- Use transactions for multi-statement operations
- Handle connection pooling appropriately

## Best Practices

1. **Dependency Management**: Run `go mod tidy` before committing
2. **Error Checking**: Always check errors from I/O operations
3. **Resource Cleanup**: Use `defer` for closing files, readers, and connections
4. **Constants**: Use all-caps with underscores for const names (e.g., `MaxBatchSize`)
5. **Context**: Use `context.Context` for request-scoped values and cancellation

## Additional Resources

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Echo Framework Documentation](https://echo.labstack.com/)
