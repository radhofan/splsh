package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"splsh/internal/manifest"
)

var ErrNoProjectRoot = errors.New("could not find splsh.yaml in current or parent directories")

type Project struct {
	Root string
}

func Find(startDir string) (*Project, error) {
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	current := abs
	for {
		manifestPath := filepath.Join(current, manifest.ManifestFilename)
		info, err := os.Stat(manifestPath)
		if err == nil && !info.IsDir() {
			return &Project{Root: current}, nil
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	return nil, ErrNoProjectRoot
}

func Init(dir string) (*Project, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	p := &Project{Root: abs}

	manifestPath := filepath.Join(p.Root, manifest.ManifestFilename)
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		m := &manifest.Manifest{
			Tools: manifest.DetectTools(p.Root),
		}
		if err := manifest.Save(manifestPath, m); err != nil {
			return nil, fmt.Errorf("failed to save manifest: %w", err)
		}
	}

	if err := p.EnsureStructure(); err != nil {
		return nil, err
	}

	if err := p.EnsureGitignore(); err != nil {
		return nil, err
	}

	return p, nil
}

func (p *Project) SplshDir() string {
	return filepath.Join(p.Root, ".splsh")
}

func (p *Project) ToolsDir() string {
	return filepath.Join(p.SplshDir(), "tools")
}

func (p *Project) ServicesDir() string {
	return filepath.Join(p.SplshDir(), "services")
}

func (p *Project) DownloadsDir() string {
	return filepath.Join(p.SplshDir(), "downloads")
}

func (p *Project) CacheDir() string {
	return filepath.Join(p.SplshDir(), "cache")
}

func (p *Project) StateDir() string {
	return filepath.Join(p.SplshDir(), "state")
}

func (p *Project) ManifestPath() string {
	return filepath.Join(p.Root, manifest.ManifestFilename)
}

func (p *Project) EnsureStructure() error {
	dirs := []string{
		p.ToolsDir(),
		p.ServicesDir(),
		p.DownloadsDir(),
		p.CacheDir(),
		p.StateDir(),
	}

	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", d, err)
		}
	}

	return nil
}

func (p *Project) EnsureGitignore() error {
	gitignorePath := filepath.Join(p.Root, ".gitignore")
	entry := ".splsh/"

	data, err := os.ReadFile(gitignorePath)
	if os.IsNotExist(err) {
		return os.WriteFile(gitignorePath, []byte(entry+"\n"), 0644)
	} else if err != nil {
		return fmt.Errorf("failed to read .gitignore: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if trimmed == ".splsh" || trimmed == ".splsh/" {
			return nil
		}
	}

	content := string(data)
	if !strings.HasSuffix(content, "\n") && len(content) > 0 {
		content += "\n"
	}
	content += entry + "\n"

	return os.WriteFile(gitignorePath, []byte(content), 0644)
}
