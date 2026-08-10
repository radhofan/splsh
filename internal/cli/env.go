package cli

import (
	"fmt"
	"os"

	"splsh/internal/environment"
	"splsh/internal/manifest"
	"splsh/internal/project"
)

func (c *CLI) runEnv(args []string) int {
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

	env := environment.New(p, m)
	binPaths, err := env.ResolveBinPaths()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving tool binary paths: %v\n", err)
		return 1
	}

	fmt.Printf("Splsh Project Root: %s\n\n", p.Root)
	fmt.Println("Project-Local Binary Directories (Prepended to PATH):")
	if len(binPaths) == 0 {
		fmt.Println("  (none provisioned yet - run 'splsh install')")
	} else {
		for _, b := range binPaths {
			fmt.Printf("  - %s\n", b)
		}
	}

	envMap, _, err := env.BuildEnvMap()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building environment map: %v\n", err)
		return 1
	}

	fmt.Println("\nConstructed Environment Modifications:")
	for k, v := range envMap {
		if k == "PATH" || k == "Path" {
			fmt.Printf("  %s=%s...\n", k, v[:min(len(v), 120)])
		}
	}

	return 0
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
