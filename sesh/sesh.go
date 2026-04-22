package sesh

import (
	"bytes"
	"fmt"
	"os/exec"
)

// IsInstalled returns true if sesh is available in PATH.
func IsInstalled() bool {
	_, err := exec.LookPath("sesh")
	return err == nil
}

// Connect creates or connects to a tmux session via sesh.
// It automatically handles session naming, creation, and switch/attach.
func Connect(path string) error {
	cmd := exec.Command("sesh", "connect", path)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("sesh connect failed: %s", out.String())
	}
	return nil
}
