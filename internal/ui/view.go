package ui

import (
	"fmt"
	"strings"

	"portkiller/internal/scanner"

	"github.com/charmbracelet/lipgloss"
)

// View renders the TUI
func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	var b strings.Builder

	// Header
	b.WriteString(m.renderHeader())
	b.WriteString("\n")

	// Search bar (if active)
	if m.searchMode || m.searchInput.Value() != "" {
		b.WriteString(m.renderSearchBar())
		b.WriteString("\n")
	}

	// Detail view overlay
	if m.showDetail {
		b.WriteString(m.renderDetailView())
		b.WriteString("\n")
		b.WriteString(m.renderFooter())
		return b.String()
	}

	// Confirmation dialog
	if m.confirmKill && m.killTarget != nil {
		b.WriteString(m.renderConfirmDialog())
		b.WriteString("\n\n")
	}

	// Table
	b.WriteString(m.renderTable())

	// Footer
	b.WriteString("\n")
	b.WriteString(m.renderFooter())

	return b.String()
}

func (m Model) renderHeader() string {
	title := titleStyle.Render("⚡ PortKiller")

	// Stats
	stats := fmt.Sprintf("%d ports", len(m.filtered))
	if m.viewMode == ViewTree {
		stats += fmt.Sprintf(" (%d processes)", len(m.treeGroups))
	}

	// View mode indicator
	viewIndicator := "[FLAT]"
	if m.viewMode == ViewTree {
		viewIndicator = "[TREE]"
	}

	right := lipgloss.NewStyle().Foreground(colorMuted).Render(stats + " " + viewIndicator)

	gap := m.width - lipgloss.Width(title) - lipgloss.Width(right)
	if gap < 0 {
		gap = 1
	}

	return title + strings.Repeat(" ", gap) + right
}

func (m Model) renderSearchBar() string {
	prefix := searchStyle.Render("Search: ")
	return prefix + m.searchInput.View()
}

func (m Model) renderConfirmDialog() string {
	action := "Kill"
	if m.forceKillMode {
		action = "FORCE KILL"
	}
	msg := fmt.Sprintf("%s process %s (PID %d) on port %d? [y/n]",
		action,
		m.killTarget.ProcessName,
		m.killTarget.PID,
		m.killTarget.Port,
	)
	return confirmStyle.Render(msg)
}

func (m Model) renderTable() string {
	if len(m.filtered) == 0 {
		return lipgloss.NewStyle().Foreground(colorMuted).Render("No listening ports found")
	}

	if m.viewMode == ViewTree {
		return m.renderTreeView()
	}

	return m.renderFlatView()
}

func (m Model) renderFlatView() string {
	var b strings.Builder

	// Calculate column widths based on terminal width
	cols := m.calcColumns()

	// Header row
	header := fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s %-*s",
		cols.pid, "PID",
		cols.name, "NAME",
		cols.port, "PORT",
		cols.typ, "TYPE",
		cols.addr, "ADDRESS",
		cols.user, "USER")
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")

	// Calculate visible rows (leave room for header, footer, status)
	visibleRows := m.height - 6
	if m.searchMode || m.searchInput.Value() != "" {
		visibleRows--
	}
	if m.confirmKill {
		visibleRows -= 2
	}
	if visibleRows < 1 {
		visibleRows = 1
	}

	// Calculate scroll offset
	start := 0
	if m.cursor >= visibleRows {
		start = m.cursor - visibleRows + 1
	}
	end := start + visibleRows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	// Render rows
	for i := start; i < end; i++ {
		p := m.filtered[i]
		row := m.renderRow(p, i, cols)

		if i == m.cursor {
			b.WriteString(selectedStyle.Render(row))
		} else if i%2 == 0 {
			b.WriteString(normalRowStyle.Render(row))
		} else {
			b.WriteString(altRowStyle.Render(row))
		}
		b.WriteString("\n")
	}

	return b.String()
}

type columnWidths struct {
	pid, name, port, typ, addr, user int
}

func (m Model) calcColumns() columnWidths {
	w := m.width
	if w < 60 {
		// Compact mode
		return columnWidths{pid: 6, name: 12, port: 6, typ: 7, addr: 10, user: 0}
	}
	if w < 100 {
		// Medium mode
		return columnWidths{pid: 7, name: 18, port: 6, typ: 8, addr: 12, user: 10}
	}
	// Wide mode - use extra space for name
	extra := w - 100
	nameWidth := 20 + extra/2
	addrWidth := 15 + extra/4
	if nameWidth > 40 {
		nameWidth = 40
	}
	if addrWidth > 25 {
		addrWidth = 25
	}
	return columnWidths{pid: 8, name: nameWidth, port: 7, typ: 8, addr: addrWidth, user: 12}
}

func (m Model) renderTreeView() string {
	var b strings.Builder

	// Header row
	header := "PROCESS (PID) → PORTS"
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")

	flatIdx := 0
	for _, group := range m.treeGroups {
		// Process header line
		procLine := fmt.Sprintf("▶ %s (PID %d) - %d port(s)",
			group.ProcessName,
			group.PID,
			len(group.Ports),
		)
		b.WriteString(lipgloss.NewStyle().Bold(true).Render(procLine))
		b.WriteString("\n")

		// Ports under this process
		for _, p := range group.Ports {
			portLine := fmt.Sprintf("  └─ :%d %s %s",
				p.Port,
				TypeBadge(p.ProcessType),
				p.Address,
			)

			if flatIdx == m.cursor {
				b.WriteString(selectedStyle.Render(portLine))
			} else {
				b.WriteString(portLine)
			}
			b.WriteString("\n")
			flatIdx++
		}
	}

	return b.String()
}

func (m Model) renderRow(p scanner.PortInfo, idx int, cols columnWidths) string {
	fav := " "
	if m.favorites[p.Port] {
		fav = "★"
	}

	name := truncate(p.ProcessName, cols.name-1)

	// Handle compact mode (no user column)
	if cols.user == 0 {
		return fmt.Sprintf("%s%-*d %-*s %-*d %-*s %-*s",
			fav,
			cols.pid-1, p.PID,
			cols.name, name,
			cols.port, p.Port,
			cols.typ, TypeBadge(p.ProcessType),
			cols.addr, truncate(p.Address, cols.addr),
		)
	}

	return fmt.Sprintf("%s%-*d %-*s %-*d %-*s %-*s %-*s",
		fav,
		cols.pid-1, p.PID,
		cols.name, name,
		cols.port, p.Port,
		cols.typ, TypeBadge(p.ProcessType),
		cols.addr, truncate(p.Address, cols.addr),
		cols.user, truncate(p.User, cols.user),
	)
}

func (m Model) renderDetailView() string {
	if m.cursor >= len(m.filtered) {
		return ""
	}

	p := m.filtered[m.cursor]
	var b strings.Builder

	// Box style
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorPrimary).
		Padding(1, 2).
		Width(m.width - 4)

	titleLine := lipgloss.NewStyle().Bold(true).Foreground(colorPrimary).Render("Process Details")
	b.WriteString(titleLine)
	b.WriteString("\n\n")

	// Process info
	b.WriteString(fmt.Sprintf("%-12s %s\n", "Name:", p.ProcessName))
	b.WriteString(fmt.Sprintf("%-12s %d\n", "PID:", p.PID))
	b.WriteString(fmt.Sprintf("%-12s %d\n", "Port:", p.Port))
	b.WriteString(fmt.Sprintf("%-12s %s\n", "Address:", p.Address))
	b.WriteString(fmt.Sprintf("%-12s %s\n", "User:", p.User))
	b.WriteString(fmt.Sprintf("%-12s %s\n", "Type:", p.ProcessType.String()))
	b.WriteString("\n")

	// Full command (the key info for Electron apps)
	cmdLabel := lipgloss.NewStyle().Bold(true).Render("Full Command:")
	b.WriteString(cmdLabel)
	b.WriteString("\n")

	cmd := m.detailCommand
	if cmd == "" {
		cmd = "(unable to retrieve)"
	}
	// Word wrap long commands
	if len(cmd) > m.width-10 {
		wrapped := wrapText(cmd, m.width-10)
		b.WriteString(lipgloss.NewStyle().Foreground(colorMuted).Render(wrapped))
	} else {
		b.WriteString(lipgloss.NewStyle().Foreground(colorMuted).Render(cmd))
	}

	b.WriteString("\n\n")
	b.WriteString(lipgloss.NewStyle().Foreground(colorMuted).Italic(true).Render("Press any key to close"))

	return boxStyle.Render(b.String())
}

func wrapText(s string, width int) string {
	if width <= 0 {
		return s
	}
	var result strings.Builder
	for len(s) > width {
		result.WriteString(s[:width])
		result.WriteString("\n")
		s = s[width:]
	}
	result.WriteString(s)
	return result.String()
}

func (m Model) renderFooter() string {
	// Status message
	status := ""
	if m.statusMsg != "" {
		if m.statusError {
			status = errorStyle.Render(m.statusMsg)
		} else {
			status = statusStyle.Render(m.statusMsg)
		}
		status += "\n"
	}

	// Keybind hints
	hints := "j/k:nav  enter:details  /:search  x:kill  X:force  r:refresh  f:fav  t:tree  q:quit"
	footer := footerStyle.Render(hints)

	return status + footer
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
