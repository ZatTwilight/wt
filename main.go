package main

import (
	"fmt"
	"os"

	"github.com/AlecAivazis/survey/v2"
	"github.com/kait/wt/cmd"
)

func main() {
	// Check for subcommand
	if len(os.Args) < 2 {
		// No subcommand, run interactive menu
		runInteractiveMenu()
		return
	}

	command := os.Args[1]
	switch command {
	case "switch":
		cmd.Switch()
	case "create":
		cmd.Create()
	case "list":
		cmd.List()
	case "help":
		printHelp()
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printHelp()
	}
}

func runInteractiveMenu() {
	var choice string
	prompt := &survey.Select{
		Message: "Worktree manager:",
		Options: []string{
			"Switch worktree",
			"Create worktree",
			"List worktrees",
		},
	}

	err := survey.AskOne(prompt, &choice)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	switch choice {
	case "Switch worktree":
		cmd.Switch()
	case "Create worktree":
		cmd.Create()
	case "List worktrees":
		cmd.List()
	}
}

func printHelp() {
	fmt.Println(`worktree - manage git worktrees and tmux sessions

Usage:
  worktree              Interactive menu
  worktree switch       Switch to existing worktree
  worktree create       Create new worktree
  worktree list         List all worktrees
  worktree help         Show this help

Examples:
  worktree             # Show interactive menu
  worktree switch       # Pick existing worktree via fzf
  worktree create       # Create new worktree with prompts`)
}
