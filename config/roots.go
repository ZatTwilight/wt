package config

import (
	"slices"
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// RootsFile returns the path to the roots tracking file
func RootsFile() string {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		home, _ := os.UserHomeDir()
		configDir = filepath.Join(home, ".config")
	}
	wtDir := filepath.Join(configDir, "wt")
	os.MkdirAll(wtDir, 0755)
	return filepath.Join(wtDir, "roots")
}

// LoadRoots reads known worktree roots from the config file
func LoadRoots() ([]string, error) {
	path := RootsFile()
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var roots []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && line[0] != '#' {
			roots = append(roots, line)
		}
	}
	return roots, scanner.Err()
}

// SaveRoot adds a worktree root to the config file if not already present
func SaveRoot(root string) error {
	roots, err := LoadRoots()
	if err != nil {
		return err
	}

	// Check if already exists
	if slices.Contains(roots, root) {
		return nil
	}

	path := RootsFile()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = fmt.Fprintln(f, root)
	return err
}

// IsGitRepo checks if the given path is inside a git repository
func IsGitRepo(path string) bool {
	cmd := exec.Command("git", "-C", path, "rev-parse", "--git-dir")
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run() == nil
}
