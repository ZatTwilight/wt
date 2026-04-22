package tmux

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ZatTwilight/wt/sesh"
)

// HasSession checks if a tmux session exists
func HasSession(name string) bool {
	cmd := exec.Command("tmux", "has-session", "-t", name)
	return cmd.Run() == nil
}

// CreateSession creates a new detached tmux session
func CreateSession(name, path string) error {
	if sesh.IsInstalled() {
		// sesh handles session creation in OpenSession
		return nil
	}

	cmd := exec.Command("tmux", "new-session", "-d", "-s", name, "-c", path)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create session: %s", out.String())
	}
	return nil
}

// SwitchSession switches to an existing tmux session
func SwitchSession(name string) error {
	cmd := exec.Command("tmux", "switch-client", "-t", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to switch to session %s: %w", name, err)
	}
	return nil
}

// AttachSession attaches to a session (for outside tmux)
func AttachSession(name string) error {
	cmd := exec.Command("tmux", "attach-session", "-t", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to attach to session %s: %w", name, err)
	}
	return nil
}

// IsInsideTmux checks if we're currently inside a tmux session
func IsInsideTmux() bool {
	return os.Getenv("TMUX") != ""
}

// IsRunning checks if tmux is running
func IsRunning() bool {
	cmd := exec.Command("pgrep", "tmux")
	return cmd.Run() == nil
}

// ListSessions lists all tmux sessions
func ListSessions() ([]string, error) {
	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_name}")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return nil, nil // No sessions or tmux not running
	}

	sessions := strings.Split(strings.TrimSpace(out.String()), "\n")
	return sessions, nil
}

// KillSession kills a tmux session by name.
func KillSession(name string) {
	exec.Command("tmux", "kill-session", "-t", name).Run()
}

// FindSession finds a session by name pattern
func FindSession(pattern string) (string, error) {
	sessions, err := ListSessions()
	if err != nil {
		return "", err
	}

	for _, s := range sessions {
		if strings.Contains(s, pattern) {
			return s, nil
		}
	}
	return "", nil
}

// SessionNameFromPath extracts a session name from a path
func SessionNameFromPath(path string) string {
	// Get basename
	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")
	name := parts[len(parts)-1]

	// If name is empty (root path), use parent
	if name == "" {
		name = parts[len(parts)-2]
	}

	// Sanitize name (replace dots, spaces)
	name = strings.ReplaceAll(name, ".", "_")
	name = strings.ReplaceAll(name, " ", "_")

	return name
}

// OpenSession opens or switches to a session at the given path
func OpenSession(name, path string) error {
	if sesh.IsInstalled() {
		if err := sesh.Connect(path); err == nil {
			return nil
		}
		// fall through to tmux on sesh error
	}

	// Check if session exists
	if !HasSession(name) {
		if err := CreateSession(name, path); err != nil {
			return err
		}
	}

	// Attach or switch
	if IsInsideTmux() {
		return SwitchSession(name)
	}
	return AttachSession(name)
}
