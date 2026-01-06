package engine

import (
	"fmt"
	"os/exec"
)

// Audit performs post-sync validation.
func (e *Engine) Audit() error {
	fmt.Println("Running Audit Phase...")

	// 1. Schema Validation (Placeholder)
	if err := e.validateSchema(); err != nil {
		return fmt.Errorf("schema validation failed: %w", err)
	}

	// 2. Run Tests
	// Detect language? For now assume Go.
	if err := e.runTests(); err != nil {
		return fmt.Errorf("tests failed: %w", err)
	}

	fmt.Println("Audit Passed.")
	return nil
}

func (e *Engine) validateSchema() error {
	// Check if key variables match expected types.
	// Placeholder logic.
	return nil
}

func (e *Engine) runTests() error {
	// This would likely be configurable in manifest.json
	cmd := exec.Command("go", "test", "./...")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("test command failed: %s", string(output))
	}
	return nil
}

