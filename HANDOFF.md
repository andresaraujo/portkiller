# PortKiller CLI - Handoff Summary

## Overview

Interactive TUI for viewing and killing processes on TCP ports (macOS). Built with Go + Bubbletea.

## Tech Stack

- **Go 1.21+**
- **bubbletea** - TUI framework (Elm architecture)
- **lipgloss** - Styling
- **bubbles** - Text input component
- **cobra** - CLI framework
- **yaml.v3** - Config persistence

## Project Structure

```
portkiller/
├── cmd/portkiller/main.go     # Entry point, cobra setup, config loading
├── internal/
│   ├── domain/
│   │   └── types.go           # Core types: PortInfo, ProcessType enum
│   ├── scanner/
│   │   ├── scanner.go         # lsof wrapper, GetFullCommand()
│   │   └── types.go           # Re-exports domain types for compatibility
│   ├── classifier/
│   │   └── classifier.go      # Process type detection (Web/DB/Dev/Sys)
│   ├── manager/
│   │   └── manager.go         # Kill/ForceKill with SIGTERM→SIGKILL
│   ├── ui/
│   │   ├── model.go           # Bubbletea model, state, Update()
│   │   ├── view.go            # Render logic, responsive columns
│   │   ├── keys.go            # Keybindings
│   │   └── styles.go          # Lipgloss styles, TypeBadge()
│   └── config/
│       └── config.go          # YAML config at ~/.config/portkiller/
├── go.mod
├── go.sum
├── Makefile
└── technical-design.md        # Original design doc
```

## Current Features

| Feature | Key | Notes |
|---------|-----|-------|
| Navigate | j/k, arrows | Cursor movement |
| Page nav | pgup/pgdn, ctrl+u/d | Jump 10 rows |
| Search | / | Real-time filter on name/port |
| Kill | x | With y/n confirmation |
| Force kill | X | SIGKILL immediately |
| Details | Enter | Shows full command (useful for Electron apps) |
| Refresh | r | Manual refresh (auto based on config) |
| Favorite | f | Pins port to top (★) |
| Tree view | t | Group by PID |
| Quit | q, ctrl+c | |

## Architecture Notes

### Domain Types (`internal/domain/`)
- `PortInfo` - Core struct for port/process info
- `ProcessType` - Enum: Web, Database, Dev, System, Other
- Imported by all other packages to avoid circular dependencies

### Scanner (`internal/scanner/`)
- Uses `lsof -iTCP -sTCP:LISTEN -P -n +c 0`
- Dedupes IPv4/IPv6 entries by PID+port
- Unescapes `\x20` sequences in process names
- `GetFullCommand(pid)` uses `ps -p PID -o args=`

### Classifier (`internal/classifier/`)
- Pattern matching on process name (case-insensitive substring match)
- Categories: Web, DB, Dev, System, Other
- Easy to extend - just add to pattern slices

### UI (`internal/ui/`)
- Responsive: 3 column layouts (compact/medium/wide)
- State: ports, filtered, cursor, searchMode, confirmKill, showDetail, viewMode
- Messages: tickMsg (auto-refresh), scanResultMsg, tea.KeyMsg, tea.WindowSizeMsg
- Accepts `config.Config` to initialize favorites, view mode, and refresh interval

### Config (`internal/config/`)
- Path: `~/.config/portkiller/config.yaml`
- Schema: refresh_interval, favorites, watched_ports, ui theme/default_view
- Loaded at startup and passed to UI model

## Data Flow

```
main.go: config.Load() → ui.NewModel(cfg)
                              ↓
lsof → scanner.ScanPorts() → classifier.ClassifyPorts() → model.ports
                                                              ↓
                                                        model.applyFilter()
                                                              ↓
                                                        model.filtered → view
```

## Config Integration

The config system is now wired into the UI:

| Config Field | Effect |
|--------------|--------|
| `refresh_interval` | Controls auto-refresh rate (seconds) |
| `favorites` | Pre-loaded into favorites map on startup |
| `ui.default_view` | Sets initial view mode ("flat" or "tree") |

Example `~/.config/portkiller/config.yaml`:
```yaml
refresh_interval: 5
favorites:
  - 3000
  - 8080
ui:
  theme: dark
  default_view: flat
```

## Potential Future Features

From `technical-design.md`:
- [ ] Kubernetes port-forward support
- [ ] Desktop notifications for watched ports
- [ ] Nerd Font icons (detect and use)
- [ ] Linux support (abstract scanner interface)

Other ideas:
- [ ] Persist favorites back to config on change
- [ ] Color themes (dark/light)
- [ ] Sort options (by port, name, type)
- [ ] Multi-select for batch kill
- [ ] Export to JSON/CSV
- [ ] Filter by type (show only DB, etc)

## Known Limitations

- macOS only (uses lsof)
- Requires appropriate permissions to kill processes
- Tree view navigation is basic (no collapse/expand per group)
- Favorites are loaded from config but not persisted back on change

## Build & Run

```bash
make build    # Creates ./portkiller binary
make run      # Build and run
./portkiller  # Run directly
```

## Key Files for Common Changes

| Change | File(s) |
|--------|---------|
| Add/modify domain types | `internal/domain/types.go` |
| Add process type pattern | `internal/classifier/classifier.go` |
| Add keybinding | `internal/ui/keys.go`, `internal/ui/model.go` |
| Change styling | `internal/ui/styles.go` |
| Modify table layout | `internal/ui/view.go` (calcColumns, renderRow) |
| Add config option | `internal/config/config.go`, wire in `ui/model.go` |
