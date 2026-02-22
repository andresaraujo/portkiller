# Development

## Prerequisites

- Go 1.21+ (project uses `go 1.25.4` toolchain)
- `lsof` available on PATH (standard on macOS; install via `brew install lsof` on Linux)
- `make` for build shortcuts

## Setup

```bash
# Clone
git clone <repo-url>
cd portkiller

# Install dependencies
make deps   # go mod tidy

# Build
make build  # produces ./portkiller binary

# Run
make run    # build + execute
```

## Daily Workflow

```bash
# Build and run
make run

# Run directly without rebuilding
./portkiller

# After changing go.mod/go.sum
make deps

# Remove build artifact
make clean
```

## Available Commands

| Command | Description |
|---------|-------------|
| `make build` | Compile to `./portkiller` |
| `make run` | Build and execute |
| `make install` | Copy binary to `/usr/local/bin/portkiller` |
| `make clean` | Remove `./portkiller` binary |
| `make deps` | Run `go mod tidy` |
| `go vet ./...` | Static analysis |

## Config File

The app reads/writes `~/.config/portkiller/config.yaml` (or `$XDG_CONFIG_HOME/portkiller/config.yaml`). On first run it uses built-in defaults — no manual config setup required.

```yaml
refresh_interval: 2   # seconds between auto-scans
favorites: []         # ports pinned to top of list
watched_ports: []     # reserved for future notification feature
ui:
  theme: dark         # dark | light
  default_view: flat  # flat | tree
```
