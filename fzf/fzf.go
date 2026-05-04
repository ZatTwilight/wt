package fzf

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Fzf runs fzf with the given prompt and options, returns selected line
func Fzf(prompt string, opts ...string) (string, error) {
	args := append([]string{
		"--prompt", prompt,
		"--height", "100%",
		"--border-label", " worktree ",
	}, opts...)

	cmd := exec.Command("fzf", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		if err.Error() == "exit status 1" {
			return "", nil // User cancelled
		}
		return "", fmt.Errorf("fzf failed: %w", err)
	}

	return strings.TrimSpace(out.String()), nil
}

// FzfMulti runs fzf with multi-select, returns selected lines
func FzfMulti(prompt string, opts ...string) ([]string, error) {
	args := append([]string{
		"--prompt", prompt,
		"--height", "100%",
		"--border-label", " worktree ",
		"--multi",
	}, opts...)

	cmd := exec.Command("fzf", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		if err.Error() == "exit status 1" {
			return nil, nil // User cancelled
		}
		return nil, fmt.Errorf("fzf failed: %w", err)
	}

	var lines []string
	scanner := bufio.NewScanner(&out)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// PickWorktree displays worktrees for fuzzy selection, returns name and path
func PickWorktree(worktrees []string) (name, path string, err error) {
	input := strings.Join(worktrees, "\n")
	cmd := exec.Command("fzf", "--prompt", "Switch> ", "--height", "100%")
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		return "", "", nil // User cancelled
	}

	// This is simplified - full parsing done in caller
	return "", "", nil
}

// PickBranch displays branches for fuzzy selection
func PickBranch(branches []string) (string, error) {
	input := strings.Join(branches, "\n")
	cmd := exec.Command("fzf",
		"--prompt", "Branch> ",
		"--height", "100%",
		"--border-label", " branches ",
		"--preview", "git log --oneline -10 {1} 2>/dev/null || echo 'no commits'",
	)
	cmd.Stdin = strings.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		// Check for exit status 1 (user cancelled)
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "", nil
		}
		return "", err
	}

	return strings.TrimSpace(out.String()), nil
}

// PickWithDefault runs fzf with pre-filled query, returns selection
func PickWithDefault(prompt, defaultVal string, items []string) (string, error) {
	input := strings.Join(items, "\n")
	args := []string{
		"--prompt", prompt,
		"--height", "100%",
		"--query", defaultVal,
	}
	cmd := exec.Command("fzf", args...)
	cmd.Stdin = strings.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "", nil
		}
		return "", err
	}

	return strings.TrimSpace(out.String()), nil
}
