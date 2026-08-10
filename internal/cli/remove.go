package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"splsh/internal/project"
)

func (c *CLI) runRemove(args []string) int {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting current working directory: %v\n", err)
		return 1
	}

	p, err := project.Find(wd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: no splsh environment found in %s or parent directories.\n", wd)
		return 1
	}

	splshDir := p.SplshDir()
	if err := os.RemoveAll(splshDir); err != nil {
		fmt.Fprintf(os.Stderr, "Error removing .splsh directory: %v\n", err)
	}

	manifestPath := p.ManifestPath()
	if err := os.Remove(manifestPath); err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error removing splsh.yaml: %v\n", err)
	}

	gitignorePath := filepath.Join(p.Root, ".gitignore")
	if data, err := os.ReadFile(gitignorePath); err == nil {
		lines := strings.Split(string(data), "\n")
		var newLines []string
		for _, l := range lines {
			trimmed := strings.TrimSpace(l)
			if trimmed != ".splsh" && trimmed != ".splsh/" {
				newLines = append(newLines, l)
			}
		}
		newContent := strings.Join(newLines, "\n")
		_ = os.WriteFile(gitignorePath, []byte(newContent), 0644)
	}

	fmt.Printf("[splsh] Successfully removed all splsh files and environment from %s\n", p.Root)
	return 0
}
