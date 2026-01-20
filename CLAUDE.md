# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

City-searcher is a Go application for searching cities, built with:
- **Web Framework**: Fiber v3 (RC) - Fast HTTP framework
- **Database**: PostgreSQL via GORM ORM
- **Go Version**: 1.25.5

## Development Commands

### Building and Running
```bash
go mod download        # Download dependencies
go run cmd/main.go     # Run the application
go build -o city-searcher cmd/main.go  # Build binary
```

### Testing
```bash
go test ./...          # Run all tests
go test -v ./...       # Run tests with verbose output
go test -run TestName  # Run specific test
```

### Dependency Management
```bash
go mod tidy            # Clean up dependencies
go mod vendor          # Vendor dependencies
```

## Architecture

The project follows a standard Go project structure:
- `cmd/`: Application entry points
- Main dependencies are Fiber v3 (web framework) and GORM with PostgreSQL driver

Note: The codebase is in early development with minimal implementation.

NOTE: each code what you suggested to paste - not paste if i not ask you. I need learn , and all code what you want add i must add by myself. 
Because oi learned and need understand each logic
