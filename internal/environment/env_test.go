package environment

import (
	"path/filepath"
	"strings"
	"testing"

	"splsh/internal/manifest"
	"splsh/internal/project"
)

func TestBuildEnvMap(t *testing.T) {
	tempDir := t.TempDir()
	p, err := project.Init(tempDir)
	if err != nil {
		t.Fatalf("failed to init project: %v", err)
	}

	m := manifest.NewDefaultManifest()
	env := New(p, m)

	envMap, envList, err := env.BuildEnvMap()
	if err != nil {
		t.Fatalf("unexpected error building env map: %v", err)
	}

	var pathVal string
	for k, v := range envMap {
		if strings.EqualFold(k, "PATH") {
			pathVal = v
			break
		}
	}

	if pathVal == "" {
		t.Error("expected PATH in env map, got empty string")
	}

	if len(envList) == 0 {
		t.Error("expected non-empty env list")
	}

	_ = filepath.Join(p.ToolsDir(), "node")
}
