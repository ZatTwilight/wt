package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ZatTwilight/wt/config"
	"github.com/ZatTwilight/wt/git"
	"github.com/ZatTwilight/wt/style"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wt",
	Short: "Git worktree and tmux session manager",
	Long: `Worktree manager for git worktrees with tmux integration.

Simplifies creating, switching, and managing worktrees alongside tmux sessions.

Run without arguments for interactive mode.`,
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip root check for help commands
		if cmd.Name() == "help" || cmd.Name() == "completion" {
			return nil
		}

		cwd, _ := os.Getwd()
		if config.IsGitRepo(cwd) {
			// Save the worktree root for fallback when not in a git repo
			root, err := git.GetWorktreeRoot()
			if err == nil {
				// For bare repos, git-common-dir points to .git or .bare
				// We want the parent directory as the worktree root
				if strings.HasSuffix(root, "/.bare") || strings.HasSuffix(root, "/.git") || strings.HasSuffix(root, "/.git/worktrees") {
					root = filepath.Dir(root)
				}
				config.SaveRoot(root)
			}
			return nil
		}

		// Not in a git repo - try known roots
		roots, err := config.LoadRoots()
		if err != nil {
			return fmt.Errorf("loading roots: %w", err)
		}

		if len(roots) == 0 {
			return fmt.Errorf("not in a git repository and no known worktree roots found")
		}

		var selected string
		if len(roots) == 1 {
			selected = roots[0]
			fmt.Printf("Not in git repo, using %s\n", style.Cyan(selected))
		} else {
			// Multiple roots - show picker
			fmt.Println(style.Yellow("Not in a git repository. Select a worktree root:"))
			for i, r := range roots {
				fmt.Printf("  %d. %s\n", i+1, r)
			}

			// Use fzf if available
			var err error
			selected, err = runFzf(roots, "Root> ")
			if err != nil || selected == "" {
				return fmt.Errorf("no root selected")
			}
		}

		config.SaveRoot(selected)
		return os.Chdir(selected)
	},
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
