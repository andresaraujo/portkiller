# Testing

## Status

No tests exist yet. This document captures conventions to follow when tests are added.

## Running Tests

```bash
go test ./...          # run all tests
go test ./internal/... # run internal package tests only
go test -v ./...       # verbose output
go test -race ./...    # run with race detector
```

## Recommended Test Framework

Use the Go standard library `testing` package as the baseline. Consider adding:

- [`github.com/stretchr/testify`](https://github.com/stretchr/testify) for `assert`/`require` helpers — reduces boilerplate in table-driven tests.

<!-- TODO: add testify to go.mod when first tests are written -->

## Test Conventions

- Test files live alongside the package they test: `internal/scanner/scanner_test.go`.
- Use table-driven tests for parsing and classification logic.
- Test file names mirror the source file: `classifier.go` → `classifier_test.go`.
- Test function names: `TestFuncName_Scenario` (e.g., `TestParseLine_IPv6Address`).

## Priority Test Targets

These packages have pure logic that is straightforward to unit test:

| Package | What to test |
|---------|-------------|
| `internal/scanner` | `parseLsof()` with fixture strings, `parseAddress()` for IPv4/IPv6/wildcard |
| `internal/classifier` | `Classify()` for each `ProcessType` category and edge cases |
| `internal/config` | `DefaultConfig()` values, YAML round-trip (marshal → unmarshal) |
| `internal/manager` | `isAlive()` with a known PID (current process) |

## Coverage

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

<!-- TODO: set a coverage threshold and add it to CI when CI is configured -->
