package manifest

import (
	"path/filepath"
	"testing"
)

func TestManifestLoadSave(t *testing.T) {
	tempDir := t.TempDir()
	manifestPath := filepath.Join(tempDir, "splsh.yaml")

	m := NewDefaultManifest()
	if err := Save(manifestPath, m); err != nil {
		t.Fatalf("unexpected error saving manifest: %v", err)
	}

	loaded, err := Load(manifestPath)
	if err != nil {
		t.Fatalf("unexpected error loading manifest: %v", err)
	}

	if loaded.Tools["node"] != "24" {
		t.Errorf("expected node version 24, got %s", loaded.Tools["node"])
	}
}

func TestManifestNonExistent(t *testing.T) {
	_, err := Load("non_existent_file.yaml")
	if err == nil {
		t.Error("expected error for non-existent file, got nil")
	}
}
