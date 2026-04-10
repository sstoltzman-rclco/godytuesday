---
description: Go coding conventions for the godytuesday project
globs: "*.go"
---

# Go Conventions

- Always use `context.Context` as first parameter for functions that make network calls
- Return `error` as the last return value — never panic in library code
- Use the functional options pattern for optional configuration: `type Option func(*config)`
- Write table-driven tests with `t.Run` subtests
- Use `golangci-lint` for linting
- Wrap errors with context: `fmt.Errorf("loading dataset %s: %w", date, err)`
- Exported functions and types must have doc comments
- Use `net/http` for HTTP — no external HTTP client libraries
- HTTP clients must have timeouts configured
- Use `io.ReadAll` sparingly — prefer streaming for large responses
