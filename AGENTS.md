# Working on tsk

Read README.md before editing. Prefer rg for searches.
Check for .env.local before running commands. Keep local settings and secrets out of Git.

## Go

- Keep changes focused. Prefer the standard library and existing packages.
- Parse flags and validate external values in cmd. Keep storage transactions in repository and rendering in util/printer.
- Pass context to external commands. Return errors with context and preserve their causes with %w.
- Keep existing Bolt data and JSON fields compatible. Use a temporary XDG_DATA_HOME for manual tests.
- Generate mocks with go.uber.org/mock. Mock only dependencies used by the test.
- Cover behavior changes with focused tests. Use table cases for distinct outcomes and avoid fixed future dates.

## Verification

Format with `golangci-lint fmt`. Run `go mod tidy -diff`, `golangci-lint run ./...`,
`go build ./...` and `go test -race ./...`. Inspect `git diff --check` and the staged diff.
Use the existing Makefile for cross-platform release builds.
Keep binaries in build/ and scratch files in tmp/. Report failed or skipped checks.
