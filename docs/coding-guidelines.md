# Coding Guidelines

## Code Style

- Standard Go formatting — run `gofmt` or `go fmt ./...` before committing.
- No linter config yet; `go vet ./...` is the current static analysis baseline.
- Imports grouped in the standard Go order: stdlib → third-party → internal.

## Package Boundaries

The internal packages form a strict dependency chain — no upward imports allowed:

```
domain  ←  scanner  ←  classifier  ←  manager
                                    ↑
                                   ui  ←  config
```

- `domain` has zero internal dependencies; all other packages may import it.
- `ui` is the only package that imports `scanner`, `classifier`, `manager`, and `config` together.
- Never import `ui` from any other internal package.

## Error Handling

- Functions return `error` as the last return value; callers must handle it.
- In `cmd/portkiller/main.go`, errors from `config.Load()` are non-fatal — the app falls back to `config.DefaultConfig()` with a warning to stderr.
- TUI errors (failed scan, failed kill) are surfaced via `m.statusMsg` / `m.statusError` — never `log.Fatal` or `os.Exit` from inside `internal/ui`.
- `scanner.ScanPorts()` treats `lsof` exit code 1 as an empty result (not an error) — `lsof` returns 1 when no results are found.

## Naming Conventions

- Package names are lowercase, single-word: `scanner`, `classifier`, `manager`, `config`, `domain`, `ui`.
- Exported types use full descriptive names: `PortInfo`, `ProcessType`, `TreeGroup`.
- Bubbletea message types end in `Msg`: `scanResultMsg`, `tickMsg`.
- Constants for enums use the type name as prefix: `ProcessTypeWeb`, `ProcessTypeDatabase`, `ViewFlat`, `ViewTree`.

## Adding Process Classifications

New process name patterns belong in `internal/classifier/classifier.go` in the appropriate slice (`webPatterns`, `dbPatterns`, `devPatterns`, `sysPatterns`). Matching is case-insensitive substring — no regex needed for new entries.

## TUI Conventions

- All key handling flows through `handleNormalKey`, `handleSearchKey`, or `handleConfirmKey` in `internal/ui/model.go`.
- New keybindings must be registered in `internal/ui/keys.go` and documented in the footer rendered by `internal/ui/view.go`.
- Style definitions belong in `internal/ui/styles.go` — do not inline `lipgloss` calls in `view.go`.

<!-- TODO: Add gofmt/golangci-lint to Makefile and document here -->
