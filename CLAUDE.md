# portkiller

A real-time terminal UI for inspecting and killing processes by port.

## Commands

```bash
# Build
make build          # go build -o portkiller ./cmd/portkiller
make run            # build and run
make install        # install binary to /usr/local/bin
make clean          # remove built binary
make deps           # go mod tidy

# Go
go build -o portkiller ./cmd/portkiller
go run ./cmd/portkiller
go vet ./...
go mod tidy
```

## Documentation

| Document | Purpose |
|----------|---------|
| [Architecture](docs/architecture.md) | System design, data flow, package responsibilities |
| [Development](docs/development.md) | Prerequisites, setup, daily workflow |
| [Coding Guidelines](docs/coding-guidelines.md) | Code style, error handling, naming conventions |
| [Testing](docs/testing.md) | Test commands, conventions, patterns |
| [PR Workflow](docs/pr-workflow.md) | Commits, PRs, branch naming, review process |

## Core Principles

1. **Prefer keyboard ergonomics over flag-based CLI** — interactions happen in the TUI, not through flags.
2. **macOS-first, Linux-viable** — `lsof` is the primary scanner; the abstraction in `internal/scanner` exists to allow alternative backends.
3. **Every action gives feedback** — no silent operations; kills, errors, and refreshes always update the status bar.

## Commits

Format: `<type>(<scope>): <description>`

Types: feat, fix, docs, refactor, test, chore, perf

Examples:
```
feat(scanner): deduplicate IPv4/IPv6 entries by PID+port
fix(manager): handle already-dead process on SIGTERM
chore(config): bump default refresh interval to 3s
```

## Debugging

- If the port list is empty or missing system processes, `lsof` may need elevated permissions — try running with `sudo`.
- Config issues: check `~/.config/portkiller/config.yaml`; the app falls back to defaults on parse errors.
- Build fails: run `make deps` to ensure dependencies are synced.

## Conventions

- Internal packages follow the layer pattern: `scanner` → `classifier` → `manager` → `ui`; no upward imports.
- Process classification is substring-based (see `internal/classifier/classifier.go`) — add new patterns there, not in the UI.
- Config is loaded once at startup via `config.Load()`; no runtime reloading.
