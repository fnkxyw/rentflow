# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

`rentflow` is a Go application (module name: `rentflow`, Go 1.25). The project is in its initial setup phase with no external dependencies yet.

## Common Commands

```bash
# Run the application
go run main.go

# Build
go build -o rentflow .

# Run all tests
go test ./...

# Run a single test
go test ./path/to/package -run TestFunctionName

# Run tests with verbose output
go test -v ./...

# Tidy dependencies
go mod tidy

# Lint (install golangci-lint first if needed)
golangci-lint run
```

## Architecture

Currently a single-package Go project. As the codebase grows, follow standard Go project layout conventions:

- `cmd/` — application entry points
- `internal/` — private application packages (domain logic, repositories, services)
- `pkg/` — public reusable packages
- `api/` — API definitions (protobuf, OpenAPI specs)

The project is intended to be a rental management system ("RentFlow").