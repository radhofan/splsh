package extractor

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractZip(t *testing.T) {
	tempDir := t.TempDir()
	zipPath := filepath.Join(tempDir, "test.zip")
	destDir := filepath.Join(tempDir, "extracted")

	// Create test zip
	zipFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("failed to create test zip: %v", err)
	}

	w := zip.NewWriter(zipFile)
	f, err := w.Create("testfile.txt")
	if err != nil {
		t.Fatalf("failed to create zip entry: %v", err)
	}
	f.Write([]byte("hello splsh"))
	w.Close()
	zipFile.Close()

	if err := ExtractZip(zipPath, destDir); err != nil {
		t.Fatalf("unexpected extract error: %v", err)
	}

	extractedFile := filepath.Join(destDir, "testfile.txt")
	content, err := os.ReadFile(extractedFile)
	if err != nil {
		t.Fatalf("failed to read extracted file: %v", err)
	}

	if string(content) != "hello splsh" {
		t.Errorf("expected 'hello splsh', got '%s'", string(content))
	}
}
