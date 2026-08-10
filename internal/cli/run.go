package cli

import (
	"fmt"
	"os"

	"splsh/internal/environment"
	"splsh/internal/installer"
	"splsh/internal/manifest"
	"splsh/internal/process"
	"splsh/internal/project"
	"splsh/internal/tool"
)

func (c *CLI) runTool(toolCmd string, args []string) int {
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

	// Check tool provider
	reg := tool.DefaultRegistry
	t, err := reg.Get(toolCmd)
	if err == nil {
		// Tool is supported by splsh
		toolName := t.Name()
		if versionSpec, ok := m.Tools[toolName]; ok {
			// Ensure tool is installed silently if already present
			inst := installer.New(p)
			if err := inst.EnsureInstalled(toolName, versionSpec); err != nil {
				fmt.Fprintf(os.Stderr, "Error provisioning tool '%s': %v\n", toolName, err)
				return 1
			}
		}
	}

	env := environment.New(p, m)
	binPaths, err := env.ResolveBinPaths()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving bin paths: %v\n", err)
		return 1
	}

	_, envList, err := env.BuildEnvMap()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building environment: %v\n", err)
		return 1
	}

	runner := process.NewRunner()
	exitCode, err := runner.Run(toolCmd, args, binPaths, envList, p.Root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running process '%s': %v\n", toolCmd, err)
		return 1
	}

	return exitCode
}
