This Technical Design Document (TDD) outlines the architecture for **PortKiller CLI**, a Golang-based tool designed to replicate the ergonomics and functionality of the referenced Swift application in a terminal environment.

To achieve "maximum ergonomics" in a CLI, this design prioritizes an **Interactive Terminal User Interface (TUI)** over a standard flag-based command line. This allows for real-time monitoring, filtering, and interaction (killing processes) without memorizing complex flags.

---

# Technical Design Document: PortKiller CLI

## 1. Executive Summary

**PortKiller CLI** is a terminal-based utility for macOS (and Linux) that provides a real-time view of active local TCP ports. It allows users to search, filter, and terminate processes occupying specific ports. The tool aims to bring the rich interactivity of a GUI app to the terminal using the `bubbletea` framework, focusing on speed, keyboard navigability, and visual clarity.

## 2. System Architecture

### 2.1 Tech Stack

* **Language:** Go (Golang) 1.21+
* **CLI Framework:** `spf13/cobra` (for command routing and flags).
* **TUI Framework:** `charmbracelet/bubbletea` (The Elm Architecture for Go).
* **Styling:** `charmbracelet/lipgloss` (for colors and layout).
* **System Info:** `shirou/gopsutil` (for process metadata) or direct `lsof` wrapping (for macOS parity).

### 2.2 High-Level Components

The application consists of three core layers:

1. **Data Layer (Scanner):** Interacts with the OS to fetch open ports and process details.
2. **Logic Layer (Manager):** Handles business logic (Process Type detection, Filtering, Sorting, Killing).
3. **Presentation Layer (UI):** Renders the TUI state and handles user input.

---

## 3. Core Modules Design

### 3.1 Port Scanner (`internal/scanner`)

The reference app uses `lsof` for accuracy on macOS. We will replicate this strategy for maximum compatibility, wrapping it in a Go interface to allow swapping with `gopsutil` for Linux support later.

* **Command:** `lsof -iTCP -sTCP:LISTEN -P -n +c 0`
* `-P`: No port names (numeric only).
* `-n`: No host names (IPs only).
* `+c 0`: Full command name.


* **Data Model:**
```go
type PortInfo struct {
    Port        int
    PID         int
    ProcessName string
    Address     string // e.g., "127.0.0.1" or "*"
    User        string
    Command     string // Full command line
    ProcessType ProcessType // Enum: Web, DB, Dev, System, Other
    IsActive    bool
}

```



### 3.2 Process Type Detection (`internal/classifier`)

We will port the ergonomic "Process Type" logic from `ProcessType.swift` to categorize processes visually.

* **Logic:** RegEx/Substring matching on the process name.
* **Categories & Colors:**
* **Web Server** (Blue): `nginx`, `apache`, `caddy`.
* **Database** (Purple): `postgres`, `mysql`, `redis`, `mongo`.
* **Development** (Yellow): `node`, `python`, `go`, `java`, `php`.
* **System** (Gray): `launchd`, `kernel`.
* **Other** (White): Default.



### 3.3 Port Operations Manager (`internal/manager`)

* **Kill Logic:**
1. **Graceful:** Send `syscall.SIGTERM`.
2. **Wait:** Sleep 500ms (matching the Swift app's `killGracePeriod`).
3. **Force:** If still alive, send `syscall.SIGKILL`.


* **Grouping:**
* **Flat View:** List of all ports sorted by Port #.
* **Tree View:** Grouped by PID (e.g., a single Node process holding ports 3000 and 3001).



---

## 4. User Interface (TUI) Design

The "Ergonomics" requirement drives the TUI design. It will mimic a dashboard rather than a stream of text.

### 4.1 Layout

The terminal screen will be split into three sections:

1. **Header (Top):**
* **Left:** App Title & Version.
* **Right:** Active Port Count, Filter Status.
* **Search Bar:** A text input field that filters results in real-time.


2. **Main Table (Center - Scrollable):**
* Columns: `PID | Name | Port | Type | Address | User`
* **Styling:**
* Rows alternate background colors.
* "Type" column uses pills/badges (e.g., `[ DEV ]` in yellow).
* Selected row is highlighted with an accent color.




3. **Footer (Bottom):**
* Status Bar: "Scanning...", "Killed PID 1234", or Error messages.
* **Keybind Hints:** `j/k: Nav` `/: Search` `x: Kill` `f: Favorite` `q: Quit`



### 4.2 Interactions (Keybindings)

To match the speed of the Mac app:

| Key | Action | Description |
| --- | --- | --- |
| `j` / `↓` | `CursorDown` | Move selection down. |
| `k` / `↑` | `CursorUp` | Move selection up. |
| `/` | `EnterSearch` | Focus search bar. Typing filters the list immediately. |
| `Esc` | `Clear/Back` | Clear search or selection. |
| `x` | `KillProcess` | Kill selected process (prompts confirmation). |
| `X` | `ForceKill` | Force kill immediately (skip confirmation). |
| `r` | `Refresh` | Manually refresh list (Auto-refresh is on by default, every 2s). |
| `f` | `Favorite` | Toggle "Favorite" status (pins to top). |
| `t` | `ToggleView` | Switch between Flat List and Tree View. |

---

## 5. Configuration & Persistence

The app will use a simple JSON/YAML config file stored in `XDG_CONFIG_HOME` (e.g., `~/.config/portkiller/config.yaml`) to persist user preferences, mirroring the `UserDefaults` usage in the Swift app.

**Config Schema:**

```yaml
refresh_interval: 2  # Seconds
favorites:           # List of favored ports
  - 3000
  - 8080
watched_ports:       # List of ports to notify on change
  - 5432
ui:
  theme: "dark"
  default_view: "tree" # or "flat"

```

## 6. Implementation Plan

### Phase 1: The Core (Skeleton)

1. Setup Go project with `cobra` and `bubbletea`.
2. Implement `Scanner` using `lsof` command wrapper.
3. Render a basic static list of ports in the terminal.

### Phase 2: Interactivity

1. Add `ProcessType` classification logic.
2. Implement Filter/Search logic (filtering the slice of `PortInfo`).
3. Add "Kill" functionality with `syscall`.

### Phase 3: Polish & Ergonomics

1. Implement Auto-refresh (Bubbletea `Tick` command).
2. Add config persistence (Favorites).
3. Style the table with `lipgloss` to match the visual appeal of the Mac app (using icons if Nerd Fonts are detected).

### Future Scope (Advanced Features from Reference)

* **Kubernetes Support:** Wrap `kubectl port-forward` commands (as seen in `PortForwardManager.swift`) to list active forwarders in the TUI.
* **Notifications:** Use `gen2brain/beeep` to send system desktop notifications when a "Watched" port opens or closes.

## 7. Example Code Structure (Scanner)

```go
package scanner

import (
    "os/exec"
    "strings"
    // ...
)

// ScanPorts executes lsof and parses the output
func ScanPorts() ([]PortInfo, error) {
    // Matches the reference app's lsof arguments
    cmd := exec.Command("lsof", "-iTCP", "-sTCP:LISTEN", "-P", "-n", "+c", "0")
    output, err := cmd.Output()
    if err != nil {
        return nil, err
    }
    
    return parseLsof(string(output)), nil
}

func parseLsof(raw string) []PortInfo {
    lines := strings.Split(raw, "\n")
    var ports []PortInfo
    
    // Skip header, parse lines similar to Swift's 'PortScanner.swift'
    // Extract PID, Name, Port, User
    // ...
    return ports
}

```