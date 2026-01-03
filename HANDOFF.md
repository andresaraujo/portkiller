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
├── cmd/portkiller/main.go     # Entry point, cobra setup
├── internal/
│   ├── scanner/
│   │   ├── scanner.go         # lsof wrapper, GetFullCommand()
│   │   └── types.go           # PortInfo, ProcessType enum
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
| Refresh | r | Manual refresh (auto every 2s) |
| Favorite | f | Pins port to top (★) |
| Tree view | t | Group by PID |
| Quit | q, ctrl+c | |

## Architecture Notes

### Scanner (`internal/scanner/`)
- Uses `lsof -iTCP -sTCP:LISTEN -P -n +c 0`
- Dedupes IPv4/IPv6 entries by PID+port
- Unescapes `\x20` sequences in process names
- `GetFullCommand(pid)` uses `ps -p PID -o args=`

### Classifier (`internal/classifier/`)
- Pattern matching on process name (case-insensitive)
- Categories: Web, DB, Dev, System, Other
- Easy to extend - just add to pattern slices

### UI (`internal/ui/`)
- Responsive: 3 column layouts (compact/medium/wide)
- State: ports, filtered, cursor, searchMode, confirmKill, showDetail, viewMode
- Messages: tickMsg (auto-refresh), scanResultMsg, tea.KeyMsg, tea.WindowSizeMsg

### Config (`internal/config/`)
- Path: `~/.config/portkiller/config.yaml`
- Schema: refresh_interval, favorites, watched_ports, ui theme/default_view
- **Note**: Config loading not wired into UI yet

## Data Flow

```
lsof → scanner.ScanPorts() → classifier.ClassifyPorts() → model.ports
                                                              ↓
                                                        model.applyFilter()
                                                              ↓
                                                        model.filtered → view
```

## Potential Future Features

From `technical-design.md`:
- [ ] Kubernetes port-forward support
- [ ] Desktop notifications for watched ports
- [ ] Nerd Font icons (detect and use)
- [ ] Linux support (abstract scanner interface)

Other ideas:
- [ ] Wire config into UI (persist favorites, theme, refresh interval)
- [ ] Color themes (dark/light)
- [ ] Sort options (by port, name, type)
- [ ] Multi-select for batch kill
- [ ] Export to JSON/CSV
- [ ] Filter by type (show only DB, etc)

## Known Limitations

- macOS only (uses lsof)
- Requires appropriate permissions to kill processes
- Tree view navigation is basic (no collapse/expand per group)
- Config file exists but not fully integrated with UI state

## Build & Run

```bash
make build    # Creates ./portkiller binary
make run      # Build and run
./portkiller  # Run directly
```

## Key Files for Common Changes

| Change | File(s) |
|--------|---------|
| Add process type | `internal/classifier/classifier.go` |
| Add keybinding | `internal/ui/keys.go`, `internal/ui/model.go` |
| Change styling | `internal/ui/styles.go` |
| Modify table layout | `internal/ui/view.go` (calcColumns, renderRow) |
| Add config option | `internal/config/config.go` |
