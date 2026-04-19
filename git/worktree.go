package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/AlecAivazis/survey/v2"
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
		if after, ok := strings.CutPrefix(line, "worktree "); ok {
			path := after
			current = Worktree{Path: path}
			inWorktree = true
		} else if inWorktree && strings.HasPrefix(line, "branch ") {
			current.Branch = strings.TrimPrefix(line, "branch ")
		} else if line == "bare" && excludeBare {
			inWorktree = false
			continue
		} else if line == "" && inWorktree {
			worktrees = append(worktrees, current)
			inWorktree = false
		}
	}

	return worktrees
}

func GetMainBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}

	return strings.TrimSpace(out.String()), nil
}

func RemoveBranch(name string) error {
	cmd := exec.Command("git", "branch", "-d", name)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		if strings.Contains(out.String(), "not fully merged") {
			// Branch is not fully merged, so we can't delete it
			var force bool
			confirm := &survey.Confirm{
				Message: fmt.Sprintf("Force delete branch %s?", name),
				Default: false,
			}
			if err := survey.AskOne(confirm, &force); err != nil {
				return fmt.Errorf("confirm: %w", err)
			}
			if force {
				cmd := exec.Command("git", "branch", "-D", name)
				cmd.Run() // ignore error
				return nil
			}
		}
		return fmt.Errorf("failed to remove branch: %s", out.String())
	}

	return nil
}

type Branch struct {
	Name string
	Ref  string
}

// GetBranches returns all local and remote branches
func GetBranches() ([]Branch, error) {
	cmd := exec.Command("git", "branch", "-a", "--format=%(refname):%(refname:short)")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to list branches: %w", err)
	}

	branches := strings.Split(strings.TrimSpace(out.String()), "\n")
	var parsed []Branch
	for _, b := range branches {
		parts := strings.Split(b, ":")
		if len(parts) == 2 {
			parsed = append(parsed, Branch{Name: parts[1], Ref: parts[0]})
		}
	}
	return parsed, nil
}

func CreateWorktreeAndBranch(path, fromBranch string, newBranch string) error {
	var args []string
	args = append(args, "worktree", "add", "-b", newBranch, path)
	if fromBranch != "" {
		args = append(args, fromBranch)
	} else {
		args = append(args, "--orphan")
	}
	cmd := exec.Command("git", args...)
	fmt.Printf("test cmd: %s\n", cmd.String())
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create worktree: %s", out.String())
	}

	return nil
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

// RemoveWorktree removes a worktree at the given path
func RemoveWorktree(path string, force bool) error {
	args := []string{"worktree", "remove", path}
	if force {
		args = append(args, "--force")
	}
	cmd := exec.Command("git", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to remove worktree: %s", out.String())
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
// It detects worktree setups by checking if git-dir points to a parent with multiple worktrees
func GetWorktreeRoot() (string, error) {
	// Get the git directory
	cmd := exec.Command("git", "rev-parse", "--git-common-dir")
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get git dir: %w", err)
	}

	gitDir := strings.TrimSpace(out.String())
	return gitDir, nil
}

// IsWorktreeSetup returns true if we're in a worktree-based repo (not a regular clone)
func IsWorktreeSetup() bool {
	// Check by looking for .bare or multiple worktrees
	cmd := exec.Command("git", "worktree", "list")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Run()

	lines := strings.Split(out.String(), "\n")
	worktreeCount := 0
	var barePath string

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		// Check if path ends with .bare
		parts := strings.Fields(line)
		if len(parts) > 0 && strings.HasSuffix(parts[0], ".bare") {
			barePath = parts[0]
		}
		worktreeCount++
	}

	// It's a worktree setup if we have a .bare path or more than 1 worktree
	return barePath != "" || worktreeCount > 1
}

// GetWorktreeBranches returns branches that don't have corresponding worktrees
func GetWorktreeBranches(existingWorktrees []Worktree) ([]Branch, error) {
	branches, err := GetBranches()
	if err != nil {
		return nil, err
	}
	fmt.Printf("test branches: %s\n", branches)
	fmt.Printf("test existing worktrees: %s\n", existingWorktrees)

	// Build a set of branch names that have worktrees (strip origin/ prefix)
	wtBranches := make(map[string]bool)
	for _, wt := range existingWorktrees {
		if wt.Branch != "" {
			wtBranches[wt.Branch] = true
			// Also add without origin/ prefix
			wtBranches[strings.TrimPrefix(wt.Branch, "origin/")] = true
		}
	}

	// Filter branches
	var filtered []Branch
	seen := make(map[string]bool)

	for _, b := range branches {
		// Skip if already have this branch (dedup)
		if seen[b.Ref] {
			continue
		}
		seen[b.Ref] = true

		// Skip if this branch has a worktree
		if wtBranches[b.Ref] {
			continue
		}

		// Also skip origin/HEAD (usually origin/main)
		if strings.Contains(b.Ref, "origin/HEAD") {
			continue
		}

		filtered = append(filtered, b)
	}

	return filtered, nil
}
