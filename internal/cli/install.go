package cli

import (
	"fmt"
	"os"

	"splsh/internal/installer"
	"splsh/internal/manifest"
	"splsh/internal/project"
)

func (c *CLI) runInstall(args []string) int {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting current working directory: %v\n", err)
		return 1
	}

	p, err := project.Find(wd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v. Run 'splsh init' first.\n", err)
		return 1
	}

	m, err := manifest.Load(p.ManifestPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading manifest: %v\n", err)
		return 1
	}

	if len(m.Tools) == 0 {
		fmt.Println("[splsh] No tools declared in splsh.yaml.")
		return 0
	}

	inst := installer.New(p)

	hasError := false
	for toolName, versionSpec := range m.Tools {
		if err := inst.InstallTool(toolName, versionSpec); err != nil {
			fmt.Fprintf(os.Stderr, "Error installing tool '%s': %v\n", toolName, err)
			hasError = true
		}
	}

	if hasError {
		return 1
	}

	fmt.Println("[splsh] All tools installed successfully.")
	return 0
}
