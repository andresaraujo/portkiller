package scanner

// ProcessType categorizes processes for visual distinction
type ProcessType int

const (
	ProcessTypeOther ProcessType = iota
	ProcessTypeWeb
	ProcessTypeDatabase
	ProcessTypeDev
	ProcessTypeSystem
)

func (p ProcessType) String() string {
	switch p {
	case ProcessTypeWeb:
		return "WEB"
	case ProcessTypeDatabase:
		return "DB"
	case ProcessTypeDev:
		return "DEV"
	case ProcessTypeSystem:
		return "SYS"
	default:
		return "OTHER"
	}
}

// PortInfo represents a listening TCP port and its process
type PortInfo struct {
	Port        int
	PID         int
	ProcessName string
	Address     string      // e.g., "127.0.0.1" or "*"
	User        string
	Command     string      // Full command line
	ProcessType ProcessType
}
