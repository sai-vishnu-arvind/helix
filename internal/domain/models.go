package domain

// Manifest represents the service's identity and configuration.
type Manifest struct {
	ServiceName string            `json:"service_name"`
	TeamOwner   string            `json:"team_owner"`
	Variables   map[string]string `json:"variables"`
}

// ResolutionStrategy defines how a conflict should be resolved.
type ResolutionStrategy string

const (
	ResolutionStrategyKeepUser  ResolutionStrategy = "KEEP_USER"
	ResolutionStrategyOverwrite ResolutionStrategy = "OVERWRITE"
)

// Resolution represents a specific resolution for a variable/conflict.
type Resolution struct {
	Strategy ResolutionStrategy `json:"strategy"`
	Reason   string             `json:"reason,omitempty"`
}

// ResolutionMemory represents the .sync-resolutions.json file structure.
type ResolutionMemory struct {
	LastSyncHash string                           `json:"last_sync_hash"`
	Resolutions  map[string]map[string]Resolution `json:"resolutions"` // File -> Variable -> Resolution
}

