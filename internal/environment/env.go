package environment

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"splsh/internal/manifest"
	"splsh/internal/platform"
	"splsh/internal/project"
	"splsh/internal/tool"
)

type Environment struct {
	Project  *project.Project
	Manifest *manifest.Manifest
	Platform platform.Platform
	Registry *tool.Registry
}

func New(p *project.Project, m *manifest.Manifest) *Environment {
	return &Environment{
		Project:  p,
		Manifest: m,
		Platform: platform.Current(),
		Registry: tool.DefaultRegistry,
	}
}

func (e *Environment) ResolveBinPaths() ([]string, error) {
	var allBinPaths []string

	for toolName := range e.Manifest.Tools {
		t, err := e.Registry.Get(toolName)
		if err != nil {
			continue
		}

		toolDir := filepath.Join(e.Project.ToolsDir(), t.Name())
		entries, err := os.ReadDir(toolDir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				verInstallDir := filepath.Join(toolDir, entry.Name())
				bins := t.BinPaths(verInstallDir, e.Platform)
				allBinPaths = append(allBinPaths, bins...)
			}
		}
	}

	return removeDuplicates(allBinPaths), nil
}

func (e *Environment) BuildEnvMap() (map[string]string, []string, error) {
	binPaths, err := e.ResolveBinPaths()
	if err != nil {
		return nil, nil, err
	}

	envMap := make(map[string]string)
	hostEnv := os.Environ()

	var originalPath string
	var pathKey string = "PATH"

	for _, item := range hostEnv {
		splits := strings.SplitN(item, "=", 2)
		if len(splits) == 2 {
			k, v := splits[0], splits[1]
			if strings.EqualFold(k, "PATH") {
				originalPath = v
				pathKey = k
			} else {
				envMap[k] = v
			}
		}
	}

	joinedBinPaths := strings.Join(binPaths, e.Platform.PathSeparator())
	var newPath string
	if joinedBinPaths != "" {
		if originalPath != "" {
			newPath = joinedBinPaths + e.Platform.PathSeparator() + originalPath
		} else {
			newPath = joinedBinPaths
		}
	} else {
		newPath = originalPath
	}

	envMap[pathKey] = newPath

	// Add tool-specific extra env vars
	for toolName := range e.Manifest.Tools {
		t, err := e.Registry.Get(toolName)
		if err != nil {
			continue
		}
		toolDir := filepath.Join(e.Project.ToolsDir(), t.Name())
		entries, err := os.ReadDir(toolDir)
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					verInstallDir := filepath.Join(toolDir, entry.Name())
					extra := t.EnvVars(verInstallDir, e.Platform)
					for k, v := range extra {
						envMap[k] = v
					}
				}
			}
		}
	}

	var envList []string
	for k, v := range envMap {
		envList = append(envList, fmt.Sprintf("%s=%s", k, v))
	}

	return envMap, envList, nil
}

func removeDuplicates(elements []string) []string {
	encountered := map[string]bool{}
	var result []string

	for _, v := range elements {
		if !encountered[v] {
			encountered[v] = true
			result = append(result, v)
		}
	}
	return result
}
