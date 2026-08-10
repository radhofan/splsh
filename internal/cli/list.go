package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"splsh/internal/manifest"
	"splsh/internal/platform"
	"splsh/internal/project"
	"splsh/internal/tool"
)

func (c *CLI) runList(args []string) int {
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

	fmt.Printf("Project: %s\n\n", p.Root)
	fmt.Printf("%-15s %-15s %-15s %s\n", "TOOL", "DECLARED", "INSTALLED", "STATUS")
	fmt.Println("---------------------------------------------------------------")

	plat := platform.Current()
	reg := tool.DefaultRegistry

	for toolName, versionSpec := range m.Tools {
		t, err := reg.Get(toolName)
		if err != nil {
			fmt.Printf("%-15s %-15s %-15s %s\n", toolName, versionSpec, "-", "Unsupported")
			continue
		}

		toolDir := filepath.Join(p.ToolsDir(), t.Name())
		entries, err := os.ReadDir(toolDir)

		var installedVer string = "-"
		status := "Not Installed"

		if err == nil && len(entries) > 0 {
			for _, entry := range entries {
				if entry.IsDir() {
					verDir := filepath.Join(toolDir, entry.Name())
					bins := t.BinPaths(verDir, plat)
					if len(bins) > 0 {
						installedVer = entry.Name()
						status = "Installed"
						break
					}
				}
			}
		}

		fmt.Printf("%-15s %-15s %-15s %s\n", toolName, versionSpec, installedVer, status)
	}

	return 0
}
