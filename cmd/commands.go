package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/ZatTwilight/wt/config"
	"github.com/ZatTwilight/wt/git"
	"github.com/ZatTwilight/wt/style"
	"github.com/ZatTwilight/wt/tmux"
	"github.com/spf13/cobra"
)

// runSwitch switches to an existing worktree
func runSwitch(cmd *cobra.Command, args []string) error {
	worktrees, err := git.ListWorktrees(true) // exclude bare
	if err != nil {
		return fmt.Errorf("listing worktrees: %w", err)
	}

	if len(worktrees) == 0 {
		fmt.Println("No worktrees found")
		return nil
	}

	// Format for fzf display
	var items []string
	for _, wt := range worktrees {
		name := filepath.Base(wt.Path)
		path := wt.Path
		branch := wt.Branch
		if branch == "" {
			branch = "(detached)"
		}
		items = append(items, fmt.Sprintf("%s\t%s\t%s", name, branch, path))
	}

	// Run fzf
	selected, err := runFzf(items, "Switch worktree> ")
	if err != nil {
		return fmt.Errorf("fzf: %w", err)
	}
	if selected == "" {
		fmt.Println("Cancelled")
		return nil
	}

	// Parse selection
	parts := strings.Split(selected, "\t")
	if len(parts) < 3 {
		return fmt.Errorf("invalid selection")
	}

	name := parts[0]
	path := parts[2]

	// Add session prefix if worktree setup
	prefix := sessionPrefix()
	if prefix != "" {
		name = prefix + "/" + name
	}

	fmt.Printf("Switching to %s at %s\n", name, path)
	return tmux.OpenSession(name, path)
}

// runCreate creates a new worktree
func runCreate(cmd *cobra.Command, args []string) error {
	// Get worktree root
	worktreeRoot, err := git.GetWorktreeRoot()
	if err != nil {
		return fmt.Errorf("getting worktree root: %w", err)
	}

	// Determine if worktree setup (has .bare)
	worktreeSetup := isWorktreeSetup(worktreeRoot)

	// Get current branch for defaults
	currentBranch, _ := git.GetCurrentBranch()
	if currentBranch == "" {
		currentBranch = "main"
	}

	// Collect branches
	branches, err := git.GetBranches()
	if err != nil {
		return fmt.Errorf("getting branches: %w", err)
	}

	// Ask for worktree name
	var name string
	prompt := &survey.Input{
		Message: "Worktree name:",
		Default: currentBranch,
	}
	if err := survey.AskOne(prompt, &name); err != nil {
		return fmt.Errorf("prompt: %w", err)
	}
	if name == "" {
		fmt.Println("Cancelled")
		return nil
	}

	// Ask for base branch
	baseBranch := currentBranch
	if len(args) > 0 {
		baseBranch = args[0]
	} else {
		var input []string
		for _, b := range branches {
			input = append(input, b.Name)
		}
		selected, err := runFzf(input, "Base branch> ")
		if err != nil {
			return fmt.Errorf("branch picker: %w", err)
		}
		if selected != "" {
			baseBranch = selected
		}
	}

	// Ask if creating new branch
	var createNew bool
	confirm := &survey.Confirm{
		Message: fmt.Sprintf("Create new branch from %s?", baseBranch),
		Default: false,
	}
	if err := survey.AskOne(confirm, &createNew); err != nil {
		return fmt.Errorf("confirm: %w", err)
	}

	branch := baseBranch
	if createNew {
		var newName string
		prompt := &survey.Input{
			Message: "New branch name:",
			Default: name,
		}
		if err := survey.AskOne(prompt, &newName); err != nil {
			return fmt.Errorf("new branch name: %w", err)
		}
		if newName == "" {
			fmt.Println("Cancelled")
			return nil
		}

		fmt.Printf("Creating branch %s from %s\n", newName, baseBranch)
		if err := git.CreateBranch(newName, baseBranch); err != nil {
			return fmt.Errorf("creating branch: %w", err)
		}
		branch = newName
	}

	// Create worktree
	worktreePath := filepath.Join(worktreeRoot, name)
	fmt.Printf("Creating worktree at %s\n", worktreePath)

	if err := git.CreateWorktree(worktreePath, branch); err != nil {
		return fmt.Errorf("creating worktree: %w", err)
	}

	// Add .bare marker
	exec.Command("touch", filepath.Join(worktreePath, ".bare")).Run()

	// Determine session name
	sessionName := name
	if worktreeSetup {
		repoName := filepath.Base(worktreeRoot)
		sessionName = fmt.Sprintf("%s/%s", repoName, name)
	}

	// Create and switch to tmux session
	fmt.Printf("Creating tmux session: %s\n", sessionName)
	if err := tmux.CreateSession(sessionName, worktreePath); err != nil {
		return fmt.Errorf("creating tmux session: %w", err)
	}

	return tmux.OpenSession(sessionName, worktreePath)
}

// runList lists all worktrees
func runList(cmd *cobra.Command, args []string) error {
	worktrees, err := git.ListWorktrees(true)
	if err != nil {
		return fmt.Errorf("listing worktrees: %w", err)
	}

	if len(worktrees) == 0 {
		fmt.Println("No worktrees found")
		return nil
	}

	prefix := sessionPrefix()

	fmt.Println("Worktrees:")
	fmt.Println("─────────")
	for _, wt := range worktrees {
		name := filepath.Base(wt.Path)
		if prefix != "" {
			name = prefix + "/" + name
		}

		branch := wt.Branch
		if branch == "" {
			branch = "(detached)"
		}

		status := "   "
		if tmux.HasSession(name) {
			status = "tmux"
		}

		fmt.Printf("  %-30s %-20s %s\n", name, branch, status)
	}

	return nil
}

// runInteractive shows the main fuzzy picker with worktrees, branches, and create option
func runInteractive(cmd *cobra.Command, args []string) error {
	// Get current directory to hide current worktree
	currentDir, _ := os.Getwd()

	// Collect worktrees (exclude bare repo itself)
	worktrees, err := git.ListWorktrees(true)
	if err != nil {
		return fmt.Errorf("listing worktrees: %w", err)
	}

	// Filter worktrees: remove bare repo and current worktree
	var filteredWorktrees []git.Worktree
	for _, wt := range worktrees {
		// Skip if this is the bare repo directory (parent of worktrees)
		if strings.HasSuffix(wt.Path, "/.bare") || wt.Path == "" {
			continue
		}
		// Skip if this is the current worktree
		if wt.Path == currentDir {
			continue
		}
		filteredWorktrees = append(filteredWorktrees, wt)
	}

	// Get branches that don't have worktrees yet
	branches, err := git.GetWorktreeBranches(worktrees)
	if err != nil {
		return fmt.Errorf("getting branches: %w", err)
	}
	// Fixed max display width - truncate with ellipsis if longer
	const maxNameWidth = 30

	// Build fzf input
	var lines bytes.Buffer

	// Worktrees section
	if len(filteredWorktrees) > 0 {
		for _, wt := range filteredWorktrees {
			name := filepath.Base(wt.Path)
			branch := wt.Branch
			if branch == "" {
				branch = "detached"
			}
			session, err := tmux.FindSession(name)
			if err != nil {
				return fmt.Errorf("finding session: %w", err)
			}
			displayName := name
			if session != "" {
				displayName = style.BoldCyan(name)
			}
			fmt.Fprintf(&lines, "%s  %s  %s\n", style.Green(style.IconTree), style.FormatName(displayName, maxNameWidth), style.Gray("("+branch+")"))
		}
	}

	// Build list of existing local branch names
	allBranches, err := git.GetBranches()
	if err != nil {
		return fmt.Errorf("getting branches: %w", err)
	}
	existingBranches := []string{}
	for _, b := range allBranches {
		if !strings.HasPrefix(b.Ref, "refs/remotes/") {
			existingBranches = append(existingBranches, b.Name)
		}
	}

	// Branches section
	if len(branches) > 0 {
		for _, b := range branches {
			// Label as local or remote
			branchType := "local"
			if strings.HasPrefix(b.Ref, "refs/remotes/") {
				branchType = "remote"
			}
			fmt.Fprintf(&lines, "%s  %s  %s%s\n", style.Yellow(style.IconBolt), style.FormatName(b.Name, maxNameWidth), style.Gray("("+b.Ref+")"), style.Gray("["+branchType+"]"))
		}
	}

	// Run fzf
	selected, key, err := runFzfStyledResult(lines.String(), "Select> ")
	if err != nil {
		return fmt.Errorf("fzf: %w", err)
	}
	if selected == "" {
		return nil
	}

	// Parse selection (strip ansi codes and markers)
	selected = style.Strip(strings.TrimSpace(selected))
	selected = trimSequentialSpaces(strings.TrimSpace(selected))

	// Find matching worktree
	var matchedWorktree *git.Worktree
	for _, wt := range filteredWorktrees {
		name := filepath.Base(wt.Path)
		branch := wt.Branch
		if branch == "" {
			branch = "detached"
		}
		expected := fmt.Sprintf("%s (%s)", name, branch)
		if strings.TrimSpace(selected) == expected || strings.TrimSpace(selected) == name {
			matchedWorktree = &wt
			break
		}
	}

	// Handle Ctrl+D (delete)
	if key == "ctrl-d" {
		if matchedWorktree != nil {
			return deleteWorktree(matchedWorktree)
		}
		fmt.Println("Can only delete worktrees, not branches")
		return nil
	}

	// Handle Ctrl+X (Kill session)
	if key == "ctrl-x" {
		if matchedWorktree != nil {
			name := filepath.Base(matchedWorktree.Path)
			session, err := tmux.FindSession(name)
			if err != nil {
				return fmt.Errorf("finding session: %w", err)
			}
			if session != "" {
				fmt.Printf("Killing tmux session: %s\n", session)
				tmux.KillSession(session)
				runInteractive(cmd, args)
				return nil
			}
		}
		fmt.Println("Can only kill sessions, not branches")
		return nil
	}

	// Normal selection (Enter)
	if matchedWorktree != nil {
		return switchToWorktree(filepath.Base(matchedWorktree.Path))
	}

	// Must be a branch
	for _, b := range branches {
		expected := fmt.Sprintf("%s (%s)", b.Name, b.Ref)
		if strings.HasPrefix(strings.TrimSpace(selected), expected) || strings.TrimSpace(selected) == b.Name {
			return createFromBranch(b, existingBranches)
		}
	}

	return createBranchAndWorktree(selected)
}

// deleteWorktree prompts for confirmation and removes a worktree
func deleteWorktree(wt *git.Worktree) error {
	name := filepath.Base(wt.Path)

	// Confirm deletion
	var confirm bool
	prompt := &survey.Confirm{
		Message: fmt.Sprintf("Delete worktree %s (%s)?", name, wt.Branch),
		Default: false,
	}
	if err := survey.AskOne(prompt, &confirm); err != nil {
		return fmt.Errorf("prompt: %w", err)
	}
	if !confirm {
		fmt.Println("Cancelled")
		return nil
	}

	// Kill tmux session if it exists
	prefix := sessionPrefix()
	sessionName := name
	if prefix != "" {
		sessionName = prefix + "/" + name
	}
	if tmux.HasSession(sessionName) {
		fmt.Printf("Killing tmux session: %s\n", sessionName)
		tmux.KillSession(sessionName)
	}

	// Remove the worktree
	fmt.Printf("Removing worktree: %s\n", name)
	if err := git.RemoveWorktree(wt.Path, true); err != nil {
		return fmt.Errorf("removing worktree: %w", err)
	}

	// Remove the branch locally
	fmt.Printf("Removing branch: %s\n", name)
	if err := git.RemoveBranch(name); err != nil {
		return fmt.Errorf("removing branch: %w", err)
	}

	fmt.Printf("Worktree %s removed\n", name)
	return nil
}

// Helper functions

// fzfBaseArgs returns the fzf binary name and args depending on the environment.
// - Plain terminal: fzf with 60% height and border
// - Tmux regular pane: fzf-tmux centered popup with 60% height and border
// - Tmux popup: fzf with no height flag, fills popup via alternate screen
func fzfBaseArgs(prompt string, extra ...string) (string, []string) {
	// Env var override for tmux popup detection (works on all tmux versions)
	if os.Getenv("WT_POPUP") == "1" {
		// Inside tmux popup: fill the pane, no borders, override any FZF_DEFAULT_OPTS defaults
		args := []string{
			"--prompt", prompt,
			"--height", "100%",
			"--border=none",
			"--layout=reverse",
		}
		return "fzf", append(args, extra...)
	}

	// Plain terminal: inline height with border
	if os.Getenv("TMUX") == "" {
		args := []string{"--prompt", prompt, "--height", "60%", "--border-label", "  wt  "}
		return "fzf", append(args, extra...)
	}

	// Tmux: try #{popup} format (tmux 3.3+)
	out, err := exec.Command("tmux", "display-message", "-p", "#{popup}").Output()
	if err == nil && strings.TrimSpace(string(out)) == "1" {
		// Inside a tmux popup: fill the pane, no borders
		args := []string{
			"--prompt", prompt,
			"--height", "100%",
			"--border=none",
			"--layout=reverse",
		}
		return "fzf", append(args, extra...)
	}

	// Tmux regular pane: use fzf-tmux centered popup
	args := []string{"-w", "80%", "-h", "60%", "--layout=reverse", "--prompt", prompt, "--border-label", "  wt  "}
	return "fzf-tmux", append(args, extra...)
}

func runFzf(items []string, prompt string) (string, error) {
	if len(items) == 0 {
		return "", nil
	}

	input := strings.Join(items, "\n")
	ctx, cancel := context.WithTimeout(context.Background(), timeout*time.Second)
	defer cancel()

	var buf bytes.Buffer
	name, args := fzfBaseArgs(prompt)
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = &buf
	runErr := cmd.Run()

	if runErr != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", nil
		}
		if exitErr, ok := runErr.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "", nil
		}
		return "", runErr
	}

	return strings.TrimSpace(buf.String()), nil
}

func switchToWorktree(name string) error {
	worktrees, err := git.ListWorktrees(true)
	if err != nil {
		return err
	}

	for _, wt := range worktrees {
		if filepath.Base(wt.Path) == name {
			prefix := sessionPrefix()
			sessionName := name
			if prefix != "" {
				sessionName = prefix + "/" + name
			}

			fmt.Printf("Switching to %s at %s\n", sessionName, wt.Path)
			return tmux.OpenSession(sessionName, wt.Path)
		}
	}

	return fmt.Errorf("worktree not found: %s", name)
}

func createBranchAndWorktree(branchName string) error {
	branchName = strings.TrimSpace(branchName)
	// Get worktree root
	worktreeRoot, err := git.GetWorktreeRoot()
	if err != nil {
		return fmt.Errorf("getting worktree root: %w", err)
	}
	worktreeSetup := isWorktreeSetup(worktreeRoot)
	worktreePath := filepath.Join(worktreeRoot, branchName)

	mainBranch, err := git.GetMainBranch()
	if err != nil {
		return fmt.Errorf("getting main branch: %w", err)
	}

	if err := git.CreateWorktreeAndBranch(worktreePath, mainBranch, branchName); err != nil {
		return fmt.Errorf("creating worktree: %w", err)
	}

	// Session name
	sessionName := branchName
	if worktreeSetup {
		repoName := filepath.Base(worktreeRoot)
		sessionName = fmt.Sprintf("%s/%s", repoName, branchName)
	}

	// Create and switch to tmux session
	fmt.Printf("Creating tmux session: %s\n", sessionName)
	if err := tmux.CreateSession(sessionName, worktreePath); err != nil {
		return fmt.Errorf("creating tmux session: %w", err)
	}

	return tmux.OpenSession(sessionName, worktreePath)
}

func createFromBranch(branch git.Branch, existingBranches []string) error {
	// Get worktree root
	worktreeRoot, err := git.GetWorktreeRoot()
	if err != nil {
		return fmt.Errorf("getting worktree root: %w", err)
	}

	worktreeSetup := isWorktreeSetup(worktreeRoot)
	isRemoteBranch := strings.HasPrefix(branch.Ref, "refs/remotes/")

	// For remote branches, check if local already exists
	if isRemoteBranch {
		// Strip "origin/" prefix to get base name
		baseName := strings.TrimPrefix(branch.Name, "origin/")

		// Check if local branch exists
		localExists := slices.Contains(existingBranches, baseName)
		fmt.Println("localExists", localExists)
		fmt.Println("baseName", baseName)
		fmt.Println("existingBranches", existingBranches)

		if localExists {
			// Find next available suffix (-2, -3, etc.)
			suffix := 2
			defaultNewName := fmt.Sprintf("%s-%d", baseName, suffix)
			for {
				exists := slices.Contains(existingBranches, defaultNewName)
				if !exists {
					break
				}
				suffix++
				defaultNewName = fmt.Sprintf("%s-%d", baseName, suffix)
			}

			// Ask for new branch name with auto-suggested default
			var newBranchName string
			prompt := &survey.Input{
				Message: fmt.Sprintf("Local '%s' exists. New branch name:", baseName),
				Default: defaultNewName,
			}
			if err := survey.AskOne(prompt, &newBranchName); err != nil {
				return fmt.Errorf("prompt: %w", err)
			}
			if newBranchName == "" {
				fmt.Println("Cancelled")
				return nil
			}

			// Use the remote as base, create new branch
			// Ask for worktree name
			var name string
			prompt2 := &survey.Input{
				Message: "Worktree name:",
				Default: newBranchName,
			}
			if err := survey.AskOne(prompt2, &name); err != nil {
				return fmt.Errorf("prompt: %w", err)
			}
			if name == "" {
				fmt.Println("Cancelled")
				return nil
			}

			worktreePath := filepath.Join(worktreeRoot, name)
			fmt.Printf("Creating worktree at %s from %s\n", worktreePath, branch.Name)

			if err := git.CreateWorktreeAndBranch(worktreePath, branch.Ref, newBranchName); err != nil {
				return fmt.Errorf("creating worktree: %w", err)
			}

			// Create and switch to tmux session
			sessionName := name
			if worktreeSetup {
				repoName := filepath.Base(worktreeRoot)
				sessionName = fmt.Sprintf("%s/%s", repoName, name)
			}

			fmt.Printf("Creating tmux session: %s\n", sessionName)
			if err := tmux.CreateSession(sessionName, worktreePath); err != nil {
				return fmt.Errorf("creating tmux session: %w", err)
			}
			return tmux.OpenSession(sessionName, worktreePath)

		} else {
			// No local branch exists - allow detached HEAD or new branch
			var createNew bool
			confirm := &survey.Confirm{
				Message: fmt.Sprintf("Create new branch from %s?", branch.Name),
				Default: true,
			}
			if err := survey.AskOne(confirm, &createNew); err != nil {
				return fmt.Errorf("confirm: %w", err)
			}

			var name string
			prompt := &survey.Input{
				Message: "Worktree name:",
				Default: baseName,
			}
			if err := survey.AskOne(prompt, &name); err != nil {
				return fmt.Errorf("prompt: %w", err)
			}
			if name == "" {
				fmt.Println("Cancelled")
				return nil
			}

			worktreePath := filepath.Join(worktreeRoot, name)
			fmt.Printf("Creating worktree at %s\n", worktreePath)

			if createNew {
				// Create new branch with same name as base
				if err := git.CreateWorktreeAndBranch(worktreePath, branch.Ref, baseName); err != nil {
					return fmt.Errorf("creating worktree: %w", err)
				}

				// Session name
				sessionName := name
				if worktreeSetup {
					repoName := filepath.Base(worktreeRoot)
					sessionName = fmt.Sprintf("%s/%s", repoName, name)
				}

				fmt.Printf("Creating tmux session: %s\n", sessionName)
				if err := tmux.CreateSession(sessionName, worktreePath); err != nil {
					return fmt.Errorf("creating tmux session: %w", err)
				}
				return tmux.OpenSession(sessionName, worktreePath)

			} else {
				// Use remote branch directly (detached HEAD)
				if err := git.CreateWorktree(worktreePath, branch.Ref); err != nil {
					return fmt.Errorf("creating worktree: %w", err)
				}

				// Session name
				sessionName := name
				if worktreeSetup {
					repoName := filepath.Base(worktreeRoot)
					sessionName = fmt.Sprintf("%s/%s", repoName, name)
				}

				fmt.Printf("Creating tmux session: %s\n", sessionName)
				if err := tmux.CreateSession(sessionName, worktreePath); err != nil {
					return fmt.Errorf("creating tmux session: %w", err)
				}
				return tmux.OpenSession(sessionName, worktreePath)
			}
		}
	} else {
		// Local branch - original behavior
		// Ask for worktree name
		defaultName := branch.Name
		var name string
		prompt := &survey.Input{
			Message: "Worktree name:",
			Default: defaultName,
		}
		if err := survey.AskOne(prompt, &name); err != nil {
			return fmt.Errorf("prompt: %w", err)
		}
		if name == "" {
			fmt.Println("Cancelled")
			return nil
		}

		// Confirm or ask for new branch
		var createNew bool
		confirm := &survey.Confirm{
			Message: fmt.Sprintf("Create new branch from %s?", branch.Name),
			Default: false,
		}
		if err := survey.AskOne(confirm, &createNew); err != nil {
			return fmt.Errorf("confirm: %w", err)
		}

		useBranch := branch.Name
		worktreePath := filepath.Join(worktreeRoot, name)
		fmt.Printf("Creating worktree at %s\n", worktreePath)

		if createNew {
			var newName string
			prompt := &survey.Input{
				Message: "New branch name:",
				Default: name,
			}
			if err := survey.AskOne(prompt, &newName); err != nil {
				return fmt.Errorf("new branch: %w", err)
			}
			if newName == "" {
				fmt.Println("Cancelled")
				return nil
			}

			useBranch = newName
			if err := git.CreateWorktreeAndBranch(worktreePath, branch.Ref, useBranch); err != nil {
				return fmt.Errorf("creating worktree: %w", err)
			}
		} else {
			if err := git.CreateWorktree(worktreePath, useBranch); err != nil {
				return fmt.Errorf("creating worktree: %w", err)
			}
		}

		// Session name
		sessionName := name
		if worktreeSetup {
			repoName := filepath.Base(worktreeRoot)
			sessionName = fmt.Sprintf("%s/%s", repoName, name)
		}

		// Create and switch to tmux session
		fmt.Printf("Creating tmux session: %s\n", sessionName)
		if err := tmux.CreateSession(sessionName, worktreePath); err != nil {
			return fmt.Errorf("creating tmux session: %w", err)
		}

		return tmux.OpenSession(sessionName, worktreePath)
	}
}

func sessionPrefix() string {
	worktreeRoot, err := git.GetWorktreeRoot()
	if err != nil {
		return ""
	}

	barePath := filepath.Join(worktreeRoot, ".bare")
	if _, err := os.Stat(barePath); err == nil {
		return filepath.Base(worktreeRoot)
	}
	return ""
}

func isWorktreeSetup(root string) bool {
	barePath := filepath.Join(root, ".bare")
	_, err := os.Stat(barePath)
	return err == nil
}

const timeout = 60 // seconds for fzf timeout

func trimSequentialSpaces(s string) string {
	// Replace multiple spaces with a single space
	result := make([]byte, 0, len(s))
	prevSpace := false
	for _, c := range s {
		if c == ' ' {
			if prevSpace {
				continue
			}
			prevSpace = true
		} else {
			prevSpace = false
		}
		result = append(result, byte(c))
	}
	return string(result)
}

// runFzfStyledResult runs fzf with styled input and returns both the selection and any key binding
func runFzfStyledResult(input string, prompt string) (selection string, key string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout*time.Second)
	defer cancel()

	var buf bytes.Buffer
	name, args := fzfBaseArgs(prompt,
		"--bind", "enter:accept-or-print-query",
		"--expect", "ctrl-d",
		"--expect", "ctrl-x",
		"--ansi",
		"--header", style.Dim(style.Magenta("ctrl-d"))+style.Dim(": delete worktree ")+style.Dim(style.Magenta("ctrl-x"))+style.Dim(": kill session"),
	)
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = &buf
	runErr := cmd.Run()

	if runErr != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", "", nil
		}
		if exitErr, ok := runErr.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "", "", nil
		}
		return "", "", runErr
	}

	// Parse output: first line is the key (empty for enter), second line is selection
	lines := strings.SplitN(strings.TrimRight(buf.String(), "\n"), "\n", 2)
	if len(lines) == 2 {
		return lines[1], lines[0], nil
	}
	if len(lines) == 1 && lines[0] != "" {
		return lines[0], "", nil
	}
	return "", "", nil
}

func escapeForShell(s string) string {
	// Basic escaping for shell input
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "'", "'\\''")
	return s
}

// getWorktreeRootAndSave wraps git.GetWorktreeRoot and saves the root for fallback
func getWorktreeRootAndSave() (string, error) {
	root, err := git.GetWorktreeRoot()
	if err != nil {
		return "", err
	}
	// Save parent dir of .git as the worktree root
	if strings.HasSuffix(root, "/.bare") || strings.HasSuffix(root, "/.git") {
		root = filepath.Dir(root)
	}
	config.SaveRoot(root)
	return root, nil
}
