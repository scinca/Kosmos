# Device agent

This directory contains the Go background daemon installed on linux client devices.

## Conventions

- Use the Go version declared in `go.mod` and the standard library where practical.
- Keep packages focused; follow the existing `cmd/` and `internal/` boundaries.
- Pass `context.Context` through operations that can block or be canceled. Respect cancellation during shutdown and long-running work.
- Return errors to the caller with useful context; do not silently discard failures unless explicitly documented and a error would not bring any benefit.
- Keep credentials and device identity material out of logs. (Or at the minimum out of log level INFO)
- Add or update Go tests alongside behavior changes, using the existing package test style.

## Commands

- Run `go test ./...` from `agent/` for Go tests.
- Run `go vet ./...` from `agent/` for static checks when appropriate.
