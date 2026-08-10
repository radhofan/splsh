package cli

import (
	"fmt"
	"os"

	"splsh/internal/project"
)

func (c *CLI) runInit(args []string) int {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting current directory: %v\n", err)
		return 1
	}

	p, err := project.Init(wd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing project: %v\n", err)
		return 1
	}

	fmt.Printf("[splsh] Initialized project-local environment in %s\n", p.Root)
	fmt.Printf("[splsh] Created %s and updated .gitignore\n", p.ManifestPath())
	fmt.Println("[splsh] Run 'splsh install' to provision the declared environment.")
	return 0
}
