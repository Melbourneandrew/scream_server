# CLAUDE.md - Development Guide

## Build & Test Commands
- Build/run: `go run main.go`
- Run all tests: `go test ./tests/...`
- Run specific test: `go test ./tests -run TestName`
- Format code: `go fmt ./...`
- Lint code: `golint ./...` (install: `go install golang.org/x/lint/golint@latest`)

## Code Style Guidelines
- **Imports**: Standard library first, then external packages, then internal packages
- **Naming**: CamelCase for exported functions/types, camelCase for non-exported
- **Error Handling**: Return errors to caller, check errors with if statements
- **HTTP Responses**: Use Gin's c.JSON() for responses with appropriate status codes
- **Database**: Use GORM models and query methods
- **Authentication**: JWT tokens in Authorization header, validated via middleware
- **Logging**: Use Gin's built-in logger for HTTP requests, structured logging elsewhere

## Project Structure
- controllers/ - HTTP handlers
- middleware/ - Request processing middleware
- models/ - Data structures and database operations
- util/ - Helper functions
- tests/ - Test files