package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"helix/internal/engine"
	"helix/internal/git"
	"helix/internal/memory"
	"helix/internal/server"
)

var rootCmd = &cobra.Command{
	Use:   "helix",
	Short: "Helix - Stateful Boilerplate Synchronization Engine",
	Long:  `Helix eliminates "Fork & Forget" by creating an automated, intelligent, and stateful synchronization lifecycle between a central Boilerplate and N-number of inherited End Services.`,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(auditCmd)
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize service-specific variables",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Init called")
	},
}

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new service from boilerplate",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Create called")
	},
}

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Check for drift and conflicts",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Starting Validation Phase...")
		
		cwd, _ := os.Getwd()
		g := git.New(cwd)
		mem, err := memory.New(".sync-resolutions.json")
		if err != nil {
			fmt.Printf("Error loading memory: %v\n", err)
			return
		}

		eng := engine.New(g, mem)
		
		// Demo values for boilerplate
		conflicts, err := eng.Validate("https://github.com/dummy/boilerplate.git", "master")
		if err != nil {
			fmt.Printf("Validation failed: %v\n", err)
			// Proceeding anyway for demo purposes if it's just a fetch error
		}

		if len(conflicts) > 0 {
			fmt.Printf("Detected %d unresolved conflicts.\n", len(conflicts))
			fmt.Println("Starting Resolution Server...")
			srv := server.New(eng, 8080, conflicts)
			if err := srv.Start(); err != nil {
				fmt.Printf("Server failed: %v\n", err)
			}
		} else {
			fmt.Println("No conflicts detected. Ready to Sync.")
		}
	},
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Perform synchronization",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Starting Sync Phase...")
		cwd, _ := os.Getwd()
		g := git.New(cwd)
		mem, _ := memory.New(".sync-resolutions.json")
		eng := engine.New(g, mem)

		if err := eng.Sync("https://github.com/dummy/boilerplate.git", "master"); err != nil {
			fmt.Printf("Sync failed: %v\n", err)
		} else {
			fmt.Println("Sync completed successfully.")
		}
	},
}

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Run safety checks and tests",
	Run: func(cmd *cobra.Command, args []string) {
		cwd, _ := os.Getwd()
		g := git.New(cwd)
		mem, _ := memory.New(".sync-resolutions.json")
		eng := engine.New(g, mem)
		
		if err := eng.Audit(); err != nil {
			fmt.Printf("Audit failed: %v\n", err)
			os.Exit(1)
		}
	},
}
