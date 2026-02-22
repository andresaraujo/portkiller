<p align="center">
  <strong>A real-time terminal UI for inspecting and killing processes by port.</strong><br>
  No flags. No piping. Just find it and kill it.
</p>

<p align="center">
  <a href="docs/architecture.md">Architecture</a> &middot;
  <a href="docs/development.md">Development</a> &middot;
  <a href="docs/coding-guidelines.md">Guidelines</a> &middot;
  <a href="docs/testing.md">Testing</a> &middot;
  <a href="docs/pr-workflow.md">PR Workflow</a>
</p>

---

You know the dance: something's on port 3000, you don't know what, you run `lsof`, parse the PID, then kill it. portkiller makes it one step.

---

## Quick Start

```bash
git clone <repo-url>
cd portkiller
make install   # installs to /usr/local/bin
portkiller
```

Or just build and run locally:

```bash
make run
```

## Features

- Live list of all listening TCP ports, auto-refreshed every 2 seconds
- Process classification: Web, DB, Dev, System, Other — color-coded
- Real-time search — filter by port number, process name, or address
- Kill with confirmation (`x`) or force-kill immediately (`X`)
- Flat list and tree view (grouped by process) — toggle with `t`
- Favorite ports pinned to the top with `f`
- Detail view showing full command line on `enter`
- Config persistence at `~/.config/portkiller/config.yaml`

## Keybindings

| Key | Action |
|-----|--------|
| `j` / `↓` | Move down |
| `k` / `↑` | Move up |
| `/` | Search |
| `x` | Kill (with confirmation) |
| `X` | Force kill |
| `r` | Manual refresh |
| `f` | Toggle favorite |
| `t` | Toggle flat/tree view |
| `enter` | Show full command |
| `q` | Quit |

## Development

```bash
make build   # compile
make run     # build + run
make deps    # go mod tidy
go vet ./... # static analysis
```

See [Development Guide](docs/development.md) for full setup instructions.

## Documentation

| Document | Purpose |
|----------|---------|
| [Architecture](docs/architecture.md) | System design and data flow |
| [Development](docs/development.md) | Setup and daily workflow |
| [Coding Guidelines](docs/coding-guidelines.md) | Code style and conventions |
| [Testing](docs/testing.md) | Test commands and patterns |
| [PR Workflow](docs/pr-workflow.md) | Commits, PRs, and review process |

## Contributing

1. Pick or create an issue
2. Branch: `feat/<short-description>`
3. Follow the [coding guidelines](docs/coding-guidelines.md)
4. Open a PR with the checklist from [PR Workflow](docs/pr-workflow.md)
