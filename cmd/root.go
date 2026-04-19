package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wt",
	Short: "Git worktree and tmux session manager",
	Long: `Worktree manager for git worktrees with tmux integration.

Simplifies creating, switching, and managing worktrees alongside tmux sessions.

Run without arguments for interactive mode.`,
	SilenceUsage: true,
	Run: func(cmd *cobra.Command, args []string) {
		// Default to interactive mode when no args
		cmd.SetArgs([]string{"interactive"})
		cmd.Execute()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(switchCmd)
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(interactiveCmd)

	// Create command flags
	createCmd.Flags().BoolP("new-branch", "b", false, "Create new branch from base")
}

// switchCmd switches to an existing worktree
var switchCmd = &cobra.Command{
	Use:   "switch",
	Short: "Switch to existing worktree",
	RunE:  runSwitch,
}

// createCmd creates a new worktree
var createCmd = &cobra.Command{
	Use:   "create [branch]",
	Short: "Create new worktree",
	Args:  cobra.RangeArgs(0, 1),
	RunE:  runCreate,
}

// listCmd lists all worktrees
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all worktrees",
	RunE:  runList,
}

// interactiveCmd runs the interactive picker
var interactiveCmd = &cobra.Command{
	Use:   "interactive",
	Short: "Open interactive picker",
	RunE:  runInteractive,
}
