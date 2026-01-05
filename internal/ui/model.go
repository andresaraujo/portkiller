package ui

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"portkiller/internal/classifier"
	"portkiller/internal/config"
	"portkiller/internal/domain"
	"portkiller/internal/manager"
	"portkiller/internal/scanner"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// View mode for flat vs tree display
type ViewMode int

const (
	ViewFlat ViewMode = iota
	ViewTree
)

// Model is the main TUI state
type Model struct {
	ports         []domain.PortInfo
	filtered      []domain.PortInfo
	cursor        int
	width, height int
	keys          keyMap

	// Config
	cfg             config.Config
	refreshInterval time.Duration

	// Search
	searchMode  bool
	searchInput textinput.Model

	// Kill confirmation
	confirmKill   bool
	killTarget    *domain.PortInfo
	forceKillMode bool

	// View
	viewMode   ViewMode
	treeGroups []TreeGroup

	// Status
	statusMsg   string
	statusError bool

	// Favorites
	favorites map[int]bool

	// Detail view
	showDetail    bool
	detailCommand string
}

// TreeGroup represents a process with its ports (for tree view)
type TreeGroup struct {
	PID         int
	ProcessName string
	Ports       []domain.PortInfo
	Expanded    bool
}

// Tick message for auto-refresh
type tickMsg time.Time

// scanResultMsg carries scan results
type scanResultMsg struct {
	ports []domain.PortInfo
	err   error
}

// NewModel creates a new TUI model with the given config
func NewModel(cfg config.Config) Model {
	ti := textinput.New()
	ti.Placeholder = "Search ports or processes..."
	ti.CharLimit = 50

	// Convert config favorites to map
	favorites := make(map[int]bool)
	for _, port := range cfg.Favorites {
		favorites[port] = true
	}

	// Determine initial view mode from config
	viewMode := ViewFlat
	if cfg.UI.DefaultView == "tree" {
		viewMode = ViewTree
	}

	return Model{
		ports:           []domain.PortInfo{},
		filtered:        []domain.PortInfo{},
		keys:            newKeyMap(),
		cfg:             cfg,
		refreshInterval: time.Duration(cfg.RefreshInterval) * time.Second,
		searchInput:     ti,
		favorites:       favorites,
		viewMode:        viewMode,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.scan(),
		m.tick(),
	)
}

// scan runs the port scanner
func (m Model) scan() tea.Cmd {
	return func() tea.Msg {
		ports, err := scanner.ScanPorts()
		if err != nil {
			return scanResultMsg{err: err}
		}
		classifier.ClassifyPorts(ports)
		return scanResultMsg{ports: ports}
	}
}

// tick returns a tick command for auto-refresh
func (m Model) tick() tea.Cmd {
	return tea.Tick(m.refreshInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tickMsg:
		cmds = append(cmds, m.scan(), m.tick())

	case scanResultMsg:
		if msg.err != nil {
			m.statusMsg = "Error: " + msg.err.Error()
			m.statusError = true
		} else {
			m.ports = msg.ports
			m.applyFilter()
			m.buildTreeGroups()
			// Clear status on successful scan
			m.statusMsg = ""
			m.statusError = false
		}

	case tea.KeyMsg:
		// Handle confirmation mode
		if m.confirmKill {
			return m.handleConfirmKey(msg)
		}

		// Handle search mode
		if m.searchMode {
			return m.handleSearchKey(msg)
		}

		// Normal mode
		return m.handleNormalKey(msg)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Close detail view on any key if open
	if m.showDetail {
		m.showDetail = false
		m.detailCommand = ""
		return m, nil
	}

	switch {
	case msg.String() == "q" || msg.String() == "ctrl+c":
		return m, tea.Quit

	case msg.String() == "enter":
		if m.cursor < len(m.filtered) {
			p := m.filtered[m.cursor]
			m.detailCommand = scanner.GetFullCommand(p.PID)
			m.showDetail = true
		}

	case msg.String() == "j" || msg.String() == "down":
		m.cursorDown()

	case msg.String() == "k" || msg.String() == "up":
		m.cursorUp()

	case msg.String() == "g" || msg.String() == "home":
		m.cursor = 0

	case msg.String() == "G" || msg.String() == "end":
		if len(m.filtered) > 0 {
			m.cursor = len(m.filtered) - 1
		}

	case msg.String() == "ctrl+d" || msg.String() == "pgdown":
		m.pageDown()

	case msg.String() == "ctrl+u" || msg.String() == "pgup":
		m.pageUp()

	case msg.String() == "/":
		m.searchMode = true
		m.searchInput.Focus()
		return m, textinput.Blink

	case msg.String() == "x":
		if m.cursor < len(m.filtered) {
			m.confirmKill = true
			m.forceKillMode = false
			target := m.filtered[m.cursor]
			m.killTarget = &target
		}

	case msg.String() == "X":
		if m.cursor < len(m.filtered) {
			m.confirmKill = true
			m.forceKillMode = true
			target := m.filtered[m.cursor]
			m.killTarget = &target
		}

	case msg.String() == "r":
		m.statusMsg = "Refreshing..."
		m.statusError = false
		return m, m.scan()

	case msg.String() == "f":
		if m.cursor < len(m.filtered) {
			port := m.filtered[m.cursor].Port
			m.favorites[port] = !m.favorites[port]
			m.applyFilter()
		}

	case msg.String() == "t":
		if m.viewMode == ViewFlat {
			m.viewMode = ViewTree
		} else {
			m.viewMode = ViewFlat
		}
		m.buildTreeGroups()
	}

	return m, nil
}

func (m Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searchMode = false
		m.searchInput.Blur()
		m.searchInput.SetValue("")
		m.applyFilter()
		return m, nil

	case "enter":
		m.searchMode = false
		m.searchInput.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	m.applyFilter()
	return m, cmd
}

func (m Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		if m.killTarget != nil {
			var err error
			if m.forceKillMode {
				err = manager.ForceKill(m.killTarget.PID)
			} else {
				err = manager.Kill(m.killTarget.PID)
			}
			if err != nil {
				m.statusMsg = "Kill failed: " + err.Error()
				m.statusError = true
			} else {
				m.statusMsg = "Killed PID " + strconv.Itoa(m.killTarget.PID)
				m.statusError = false
			}
		}
		m.confirmKill = false
		m.killTarget = nil
		return m, m.scan()

	case "n", "N", "esc":
		m.confirmKill = false
		m.killTarget = nil
		return m, nil
	}

	return m, nil
}

func (m *Model) cursorUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *Model) cursorDown() {
	if m.cursor < len(m.filtered)-1 {
		m.cursor++
	}
}

func (m *Model) pageUp() {
	m.cursor -= 10
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) pageDown() {
	m.cursor += 10
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) applyFilter() {
	query := strings.ToLower(m.searchInput.Value())

	if query == "" {
		m.filtered = make([]scanner.PortInfo, len(m.ports))
		copy(m.filtered, m.ports)
	} else {
		m.filtered = nil
		for _, p := range m.ports {
			if m.matchesFilter(p, query) {
				m.filtered = append(m.filtered, p)
			}
		}
	}

	// Sort: favorites first, then by port
	sort.Slice(m.filtered, func(i, j int) bool {
		iFav := m.favorites[m.filtered[i].Port]
		jFav := m.favorites[m.filtered[j].Port]
		if iFav != jFav {
			return iFav
		}
		return m.filtered[i].Port < m.filtered[j].Port
	})

	// Adjust cursor if needed
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) matchesFilter(p domain.PortInfo, query string) bool {
	portStr := strconv.Itoa(p.Port)
	name := strings.ToLower(p.ProcessName)
	addr := strings.ToLower(p.Address)

	return strings.Contains(portStr, query) ||
		strings.Contains(name, query) ||
		strings.Contains(addr, query)
}

func (m *Model) buildTreeGroups() {
	groups := make(map[int]*TreeGroup)

	for _, p := range m.filtered {
		if g, ok := groups[p.PID]; ok {
			g.Ports = append(g.Ports, p)
		} else {
			groups[p.PID] = &TreeGroup{
				PID:         p.PID,
				ProcessName: p.ProcessName,
				Ports:       []domain.PortInfo{p},
				Expanded:    true,
			}
		}
	}

	m.treeGroups = nil
	for _, g := range groups {
		m.treeGroups = append(m.treeGroups, *g)
	}

	// Sort by PID
	sort.Slice(m.treeGroups, func(i, j int) bool {
		return m.treeGroups[i].PID < m.treeGroups[j].PID
	})
}
