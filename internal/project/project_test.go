package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectInitAndFind(t *testing.T) {
	tempDir := t.TempDir()

	p, err := Init(tempDir)
	if err != nil {
		t.Fatalf("unexpected error initializing project: %v", err)
	}

	if p.Root != tempDir {
		t.Errorf("expected root %s, got %s", tempDir, p.Root)
	}

	// Test find from sub directory
	subDir := filepath.Join(tempDir, "a", "b", "c")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("failed to create sub dir: %v", err)
	}

	found, err := Find(subDir)
	if err != nil {
		t.Fatalf("unexpected error finding project root: %v", err)
	}

	if found.Root != tempDir {
		t.Errorf("expected root %s, got %s", tempDir, found.Root)
	}

	// Check gitignore creation
	gitignorePath := filepath.Join(tempDir, ".gitignore")
	content, err := os.ReadFile(gitignorePath)
	if err != nil {
		t.Fatalf("failed to read gitignore: %v", err)
	}

	if !strings.Contains(string(content), ".splsh/") {
		t.Errorf("gitignore missing .splsh/ entry")
	}
}

func TestProjectFindNotFound(t *testing.T) {
	tempDir := t.TempDir()
	_, err := Find(tempDir)
	if err != ErrNoProjectRoot {
		t.Errorf("expected ErrNoProjectRoot, got %v", err)
	}
}
