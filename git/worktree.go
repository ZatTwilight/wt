package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Worktree represents a git worktree
type Worktree struct {
	Path   string
	Branch string
}

// ListWorktrees returns all git worktrees, optionally excluding the bare repo
func ListWorktrees(excludeBare bool) ([]Worktree, error) {
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	worktrees := parseWorktreeList(out.String(), excludeBare)
	return worktrees, nil
}

// parseWorktreeList parses the output of `git worktree list --porcelain`
func parseWorktreeList(output string, excludeBare bool) []Worktree {
	var worktrees []Worktree
	lines := strings.Split(output, "\n")

	var current Worktree
	var inWorktree bool

	for _, line := range lines {
		if strings.HasPrefix(line, "worktree ") {
			path := strings.TrimPrefix(line, "worktree ")
			// Skip bare repo if requested
			if excludeBare && strings.HasSuffix(path, ".bare") {
				continue
			}
			current = Worktree{Path: path}
			inWorktree = true
		} else if inWorktree && strings.HasPrefix(line, "branch ") {
			current.Branch = strings.TrimPrefix(line, "branch ")
		} else if line == "" && inWorktree {
			worktrees = append(worktrees, current)
			inWorktree = false
		}
	}

	return worktrees
}

// GetBranches returns all local and remote branches
func GetBranches() ([]string, error) {
	cmd := exec.Command("git", "branch", "-a", "--format=%(refname:short)")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to list branches: %w", err)
	}

	branches := strings.Split(strings.TrimSpace(out.String()), "\n")
	return branches, nil
}

// CreateWorktree creates a new worktree
func CreateWorktree(path, branch string) error {
	cmd := exec.Command("git", "worktree", "add", path, branch)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create worktree: %s", out.String())
	}

	return nil
}

// CreateBranch creates a new branch from an existing branch
func CreateBranch(newBranch, baseBranch string) error {
	cmd := exec.Command("git", "switch", "-c", newBranch, baseBranch)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create branch: %s", out.String())
	}

	return nil
}

// GetCurrentBranch returns the current branch of the repo
func GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}

	return strings.TrimSpace(out.String()), nil
}

// GetWorktreeRoot returns the path to the bare repo that contains this worktree
func GetWorktreeRoot() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get git dir: %w", err)
	}

	gitDir := strings.TrimSpace(out.String())
	// If gitDir ends with .bare, the parent is the worktree root
	if strings.HasSuffix(gitDir, ".bare") {
		return strings.TrimSuffix(gitDir, ".bare"), nil
	}

	// Otherwise we're in a regular repo, return current directory
	cmd = exec.Command("git", "rev-parse", "--show-toplevel")
	out.Reset()
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get repo root: %w", err)
	}

	return strings.TrimSpace(out.String()), nil
}
