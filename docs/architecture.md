# Architecture

portkiller is a macOS-first terminal UI that scans active TCP ports via `lsof`, classifies the owning processes, and lets you kill them — all without leaving the terminal.

## Project Structure

```
portkiller/
├── cmd/portkiller/      # Entry point — cobra root command, wires config + TUI
├── internal/
│   ├── classifier/      # Substring-based process type detection
│   ├── config/          # YAML config load/save (~/.config/portkiller/config.yaml)
│   ├── domain/          # Shared types: PortInfo, ProcessType
│   ├── manager/         # Process kill logic (SIGTERM → SIGKILL)
│   ├── scanner/         # lsof execution and output parsing
│   └── ui/              # Bubbletea model, update loop, views, keybindings, styles
├── CLAUDE.md
├── go.mod
└── Makefile
```

## Data Flow

```
startup
  └─ config.Load()                  # reads ~/.config/portkiller/config.yaml
  └─ ui.NewModel(cfg)               # initialises TUI state
       └─ Init()
            ├─ scan()               # goroutine: lsof → scanner.ScanPorts()
            │    └─ classifier.ClassifyPorts()  # annotates ProcessType
            │    └─ scanResultMsg{}            # returned to Update()
            └─ tick()               # time.Tick(refreshInterval) → tickMsg{}

user interaction
  └─ tea.KeyMsg → Update()
       ├─ normal mode  (nav, kill, search, favorites, view toggle)
       ├─ search mode  (textinput filters m.filtered in real time)
       └─ confirm mode (y/n kill confirmation)

kill flow
  └─ manager.Kill(pid)
       ├─ SIGTERM
       ├─ sleep 500ms
       └─ SIGKILL if still alive
  └─ scan() re-triggered after kill
```

## Package Responsibilities

| Package | Responsibility |
|---------|---------------|
| `cmd/portkiller` | Cobra root command; ties config loading to TUI startup |
| `internal/domain` | Shared types (`PortInfo`, `ProcessType`) — no dependencies on other internal packages |
| `internal/scanner` | Executes `lsof -iTCP -sTCP:LISTEN -P -n +c 0`, parses output, deduplicates by PID+port |
| `internal/classifier` | Substring-matches process names to `ProcessType` categories (Web, DB, Dev, System, Other) |
| `internal/manager` | Sends `SIGTERM`/`SIGKILL` to a PID; checks liveness with `signal(0)` |
| `internal/config` | Loads/saves YAML config from `$XDG_CONFIG_HOME/portkiller/config.yaml` |
| `internal/ui` | Full Bubbletea model: state, `Update()`, `View()`, keybindings, lipgloss styles |

<!-- TODO: Add a layout diagram of the TUI (header / table / footer zones) -->
