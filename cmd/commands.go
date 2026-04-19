package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/kait/wt/fzf"
	"github.com/kait/wt/git"
	"github.com/kait/wt/tmux"
)

// Switch allows switching between existing worktrees
func Switch() {
	worktrees, err := git.ListWorktrees(true) // exclude bare
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing worktrees: %v\n", err)
		os.Exit(1)
	}

	if len(worktrees) == 0 {
		fmt.Println("No worktrees found")
		os.Exit(0)
	}

	// Format for fzf display: "name [branch] /path/to/worktree"
	var items []string
	for _, wt := range worktrees {
		name := filepath.Base(wt.Path)
		items = append(items, fmt.Sprintf("%s\t%s\t%s", name, wt.Branch, wt.Path))
	}

	// Use fzf for selection
	selected, err := fzf.PickWithDefault("Switch> ", "", items)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if selected == "" {
		fmt.Println("Cancelled")
		os.Exit(0)
	}

	// Parse the selection (tab-separated)
	parts := strings.Split(selected, "\t")
	if len(parts) < 3 {
		fmt.Fprintf(os.Stderr, "Invalid selection format\n")
		os.Exit(1)
	}

	name := parts[0]
	path := parts[2]

	// Determine session name (include repo prefix if worktree root has .bare)
	worktreeRoot, _ := git.GetWorktreeRoot()
	barePath := filepath.Join(worktreeRoot, ".bare")
	if _, err := os.Stat(barePath); err == nil {
		// We're in a worktree setup, namespace by repo
		parentDir := filepath.Base(worktreeRoot)
		name = fmt.Sprintf("%s/%s", parentDir, name)
	}

	if err := tmux.OpenSession(name, path); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// Create guides the user through creating a new worktree
func Create() {
	// Get the worktree root (bare repo directory)
	worktreeRoot, err := git.GetWorktreeRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Check if we're in a worktree setup
	isWorktreeSetup := false
	barePath := filepath.Join(worktreeRoot, ".bare")
	if _, err := os.Stat(barePath); err == nil {
		isWorktreeSetup = true
	}

	// 1. Get current branch as default name suggestion
	currentBranch, _ := git.GetCurrentBranch()
	defaultName := strings.TrimPrefix(currentBranch, "origin/")

	// 1. Ask for worktree name
	var name string
	prompt := &survey.Input{
		Message: "Worktree name:",
		Default: defaultName,
	}
	if err := survey.AskOne(prompt, &name); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if name == "" {
		fmt.Println("Cancelled")
		os.Exit(0)
	}

	// 2. Pick base branch
	branches, err := git.GetBranches()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting branches: %v\n", err)
		os.Exit(1)
	}

	selectedBranch, err := fzf.PickBranch(branches)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if selectedBranch == "" {
		// User cancelled, use main as fallback
		selectedBranch = "main"
	}

	// 3. Ask if they want to create a new branch
	var createNewBranch bool
	confirm := &survey.Confirm{
		Message: "Create new branch from " + selectedBranch + "?",
		Default: false,
	}
	if err := survey.AskOne(confirm, &createNewBranch); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	branch := selectedBranch
	if createNewBranch {
		// Ask for new branch name
		var newBranchName string
		prompt := &survey.Input{
			Message: "New branch name:",
			Default: name,
		}
		if err := survey.AskOne(prompt, &newBranchName); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if err := git.CreateBranch(newBranchName, selectedBranch); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating branch: %v\n", err)
			os.Exit(1)
		}
		branch = newBranchName
	}

	// 4. Calculate full path
	worktreePath := filepath.Join(worktreeRoot, name)

	// 5. Create the worktree
	fmt.Printf("Creating worktree at %s from branch %s\n", worktreePath, branch)
	if err := git.CreateWorktree(worktreePath, branch); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating worktree: %v\n", err)
		os.Exit(1)
	}

	// 6. Add .bare marker for sesh
	cmd := exec.Command("touch", filepath.Join(worktreePath, ".bare"))
	cmd.Run()

	// 7. Determine session name
	sessionName := name
	if isWorktreeSetup {
		repoName := filepath.Base(worktreeRoot)
		sessionName = fmt.Sprintf("%s/%s", repoName, name)
	}

	// 8. Create tmux session
	fmt.Printf("Creating tmux session: %s\n", sessionName)
	if err := tmux.CreateSession(sessionName, worktreePath); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating tmux session: %v\n", err)
		os.Exit(1)
	}

	// 9. Switch to the session
	if err := tmux.OpenSession(sessionName, worktreePath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// List displays all worktrees
func List() {
	worktrees, err := git.ListWorktrees(true) // exclude bare
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing worktrees: %v\n", err)
		os.Exit(1)
	}

	if len(worktrees) == 0 {
		fmt.Println("No worktrees found")
		return
	}

	fmt.Println("Worktrees:")
	fmt.Println("─────────")
	for _, wt := range worktrees {
		name := filepath.Base(wt.Path)
		worktreeRoot, _ := git.GetWorktreeRoot()
		barePath := filepath.Join(worktreeRoot, ".bare")
		if _, err := os.Stat(barePath); err == nil {
			parentDir := filepath.Base(worktreeRoot)
			name = fmt.Sprintf("%s/%s", parentDir, name)
		}

		hasSession := "  "
		if tmux.HasSession(name) {
			hasSession = "tmux"
		}

		fmt.Printf("  %s [%s] %s\n", name, wt.Branch, hasSession)
	}
}
