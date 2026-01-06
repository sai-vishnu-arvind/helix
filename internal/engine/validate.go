package engine

import (
	"fmt"
	"regexp"
	"strings"

	"helix/internal/domain"
	"helix/internal/git"
	"helix/internal/memory"
)

type Engine struct {
	Git    *git.Wrapper
	Memory *memory.Store
}

type Conflict struct {
	FilePath     string
	Variable     string // Extracted variable name (optional)
	BaseValue    string
	CurrentValue string
	NewValue     string
}

func New(g *git.Wrapper, m *memory.Store) *Engine {
	return &Engine{
		Git:    g,
		Memory: m,
	}
}

// Validate performs drift detection and conflict filtering.
// It returns a list of unresolved conflicts.
func (e *Engine) Validate(boilerplateURL, upstreamBranch string) ([]Conflict, error) {
	// 1. Fetch upstream
	if err := e.Git.Fetch("upstream"); err != nil {
		return nil, fmt.Errorf("failed to fetch upstream: %w", err)
	}

	// 2. Detect Drift
	// Find common ancestor
	base, err := e.Git.MergeBase("HEAD", "upstream/"+upstreamBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to find merge base: %w", err)
	}

	rawDiff, err := e.Git.MergeTree(base, "HEAD", "upstream/"+upstreamBranch)
	if err != nil {
		// If merge-tree fails, it might just be exit code 1 due to conflicts (which is good)
		// But for this mock, we'll proceed or handle error.
		// fmt.Println("merge-tree returned error (expected for conflicts):", err)
	}
	
	conflicts := parseConflicts(rawDiff)

	// 3. Filter with Memory
	var unresolved []Conflict
	for _, c := range conflicts {
		res, found := e.Memory.GetResolution(c.FilePath, c.Variable)
		if found && res.Strategy == domain.ResolutionStrategyKeepUser {
			continue // Auto-resolved: Keep User
		}
		if found && res.Strategy == domain.ResolutionStrategyOverwrite {
			continue // Auto-resolved: Overwrite (Logic would handle this in Sync phase)
		}
		unresolved = append(unresolved, c)
	}

	return unresolved, nil
}

// parseConflicts parses git merge-tree output to find conflicts.
func parseConflicts(output string) []Conflict {
	var conflicts []Conflict
	
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "changed in both" {
			// The next line should contain the filename in "base" or "our" entry
			// Example: "  base   100644 0dd... Makefile"
			if i+1 < len(lines) {
				fields := strings.Fields(lines[i+1])
				// fields: [base, 100644, oid, filename]
				if len(fields) >= 4 {
					filename := fields[3]
					c := Conflict{
						FilePath:     filename,
						Variable:     "CONTENT_DRIFT",
						BaseValue:    "(base)",
						CurrentValue: "(current)",
						NewValue:     "(incoming)",
					}
					conflicts = append(conflicts, c)
				}
			}
		}
	}
	
	return conflicts
}

// ExtractVariable uses regex to find variable definitions.
// This is language agnostic placeholder.
func ExtractVariable(line string) string {
	// Example: PROTO_BRANCH = "..."
	re := regexp.MustCompile(`([A-Z_]+)\s?=`)
	matches := re.FindStringSubmatch(line)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}
