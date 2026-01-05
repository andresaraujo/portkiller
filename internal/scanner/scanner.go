package scanner

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"portkiller/internal/domain"
)

// ScanPorts executes lsof and returns all listening TCP ports
func ScanPorts() ([]PortInfo, error) {
	// lsof args matching the reference Swift app
	// -iTCP: only TCP
	// -sTCP:LISTEN: only listening sockets
	// -P: numeric ports (no service names)
	// -n: numeric addresses (no DNS)
	// +c 0: full command name
	cmd := exec.Command("lsof", "-iTCP", "-sTCP:LISTEN", "-P", "-n", "+c", "0")
	output, err := cmd.Output()
	if err != nil {
		// lsof returns exit code 1 if no results, which is okay
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return []PortInfo{}, nil
		}
		return nil, err
	}

	return parseLsof(string(output)), nil
}

// GetFullCommand returns the full command line for a PID
func GetFullCommand(pid int) string {
	cmd := exec.Command("ps", "-p", fmt.Sprintf("%d", pid), "-o", "args=")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

// parseLsof parses lsof output into PortInfo structs
// Example lsof output line:
// node      12345 user   23u  IPv4 0x...      0t0  TCP 127.0.0.1:3000 (LISTEN)
func parseLsof(raw string) []PortInfo {
	lines := strings.Split(raw, "\n")
	var ports []PortInfo
	seen := make(map[string]bool) // dedupe by PID+port

	// Skip header line
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}

		info := parseLine(line)
		if info != nil {
			// Dedupe: keep first occurrence (IPv4 preferred over IPv6)
			key := fmt.Sprintf("%d:%d", info.PID, info.Port)
			if !seen[key] {
				seen[key] = true
				ports = append(ports, *info)
			}
		}
	}

	return ports
}

// parseLine parses a single lsof output line
func parseLine(line string) *PortInfo {
	// lsof output is whitespace-delimited
	// Format: COMMAND PID USER FD TYPE DEVICE SIZE/OFF NODE NAME (STATE)
	// Example: rapportd 625 user 8u IPv4 0x... 0t0 TCP *:60410 (LISTEN)
	fields := regexp.MustCompile(`\s+`).Split(line, -1)
	if len(fields) < 9 {
		return nil
	}

	command := unescapeLsof(fields[0])
	pid, err := strconv.Atoi(fields[1])
	if err != nil {
		return nil
	}
	user := fields[2]

	// Find address:port - it's the field after "TCP" or "TCP6"
	var name string
	for i, f := range fields {
		if (f == "TCP" || f == "TCP6") && i+1 < len(fields) {
			name = fields[i+1]
			break
		}
	}

	if name == "" {
		return nil
	}

	addr, portStr := parseAddress(name)
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil
	}

	return &PortInfo{
		Port:        port,
		PID:         pid,
		ProcessName: command,
		Address:     addr,
		User:        user,
		Command:     command,
		ProcessType: domain.ProcessTypeOther, // Will be classified later
	}
}

// parseAddress splits "addr:port" into address and port parts
func parseAddress(name string) (string, string) {
	// Handle IPv6: [::1]:8080
	if strings.HasPrefix(name, "[") {
		idx := strings.LastIndex(name, "]:")
		if idx != -1 {
			return name[:idx+1], name[idx+2:]
		}
	}

	// Handle IPv4 and wildcard: 127.0.0.1:8080, *:8080
	idx := strings.LastIndex(name, ":")
	if idx != -1 {
		return name[:idx], name[idx+1:]
	}

	return name, ""
}

// unescapeLsof converts lsof escape sequences like \x20 to actual characters
func unescapeLsof(s string) string {
	// Replace \xNN hex escapes
	re := regexp.MustCompile(`\\x([0-9a-fA-F]{2})`)
	return re.ReplaceAllStringFunc(s, func(match string) string {
		hex := match[2:] // skip \x
		val, err := strconv.ParseInt(hex, 16, 32)
		if err != nil {
			return match
		}
		return string(rune(val))
	})
}
