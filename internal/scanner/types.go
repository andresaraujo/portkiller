package scanner

// Re-export domain types for backward compatibility
// TODO: Update consumers to import from domain directly

import "portkiller/internal/domain"

type ProcessType = domain.ProcessType

const (
	ProcessTypeOther    = domain.ProcessTypeOther
	ProcessTypeWeb      = domain.ProcessTypeWeb
	ProcessTypeDatabase = domain.ProcessTypeDatabase
	ProcessTypeDev      = domain.ProcessTypeDev
	ProcessTypeSystem   = domain.ProcessTypeSystem
)

type PortInfo = domain.PortInfo
