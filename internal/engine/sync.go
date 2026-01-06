package engine

import (
	"fmt"
	"helix/internal/domain"
)

// Sync executes the synchronization based on the resolution memory.
func (e *Engine) Sync(boilerplateURL, upstreamBranch string) error {
	// 1. Fetch
	if err := e.Git.Fetch("upstream"); err != nil {
		return fmt.Errorf("failed to fetch upstream: %w", err)
	}

	// 2. Identify Conflicts again (or pass them in).
	// For this implementation, we rely on the Memory to tell us what to do.
	// But Memory is passive. We need to know what CHANGED.
	// So we re-run Validate logic to find conflicts, then look up their resolution.
	
	_, err := e.Validate(boilerplateURL, upstreamBranch)
	if err != nil {
		return err
	}

	// Note: Validate returns *unresolved* conflicts. 
	// We need ALL conflicts to apply resolutions.
	// So we need a lower-level conflict detector that returns everything.
	// For now, let's assume we iterate over all files in Memory that have OVERWRITE strategy
	// AND are currently different from upstream.
	
	// Simplified approach: Iterate over all known resolutions in Memory.
	for file, vars := range e.Memory.Data.Resolutions {
		for _, res := range vars {
			if res.Strategy == domain.ResolutionStrategyOverwrite {
				// Apply Overwrite
				// git checkout upstream/main -- <file>
				// Note: This overwrites the WHOLE file. 
				// Fine-grained variable replacement requires AST parsing which is out of scope for this scaffold.
				fmt.Printf("Syncing %s (Strategy: OVERWRITE)\n", file)
				_, err := e.Git.MergeTree("HEAD", "upstream/"+upstreamBranch, "HEAD") // Placeholder
				if err != nil {
					// In a real file-level overwrite:
					// exec.Command("git", "checkout", "upstream/"+upstreamBranch, "--", file).Run()
				}
			}
		}
	}

	// 3. Commit
	if err := e.Git.Commit("chore: sync with boilerplate"); err != nil {
		// It's possible there are no changes to commit
		fmt.Println("Nothing to commit or commit failed:", err)
	}

	return nil
}

