package downloader

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ProgressFunc func(downloaded, total int64)

type Downloader struct {
	Client *http.Client
}

func New() *Downloader {
	return &Downloader{
		Client: &http.Client{
			Timeout: 30 * time.Minute,
		},
	}
}

func (d *Downloader) Download(url, destPath string, expectedSHA256 string, onProgress ProgressFunc) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "splsh-dev-environment-manager")

	resp, err := d.Client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http request failed with status %s for url: %s", resp.Status, url)
	}

	tmpPath := destPath + ".tmp"
	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer func() {
		tmpFile.Close()
		os.Remove(tmpPath)
	}()

	hasher := sha256.New()
	writer := io.MultiWriter(tmpFile, hasher)

	if onProgress != nil {
		progressWriter := &passThroughProgress{
			Writer:     writer,
			Total:      resp.ContentLength,
			OnProgress: onProgress,
		}
		writer = progressWriter
	}

	if _, err := io.Copy(writer, resp.Body); err != nil {
		return fmt.Errorf("failed to write download data: %w", err)
	}

	if expectedSHA256 != "" {
		computedSHA256 := hex.EncodeToString(hasher.Sum(nil))
		if !strings.EqualFold(computedSHA256, expectedSHA256) {
			return fmt.Errorf("checksum verification failed: expected %s, got %s", expectedSHA256, computedSHA256)
		}
	}

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close downloaded temp file: %w", err)
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("failed to move temp file to destination: %w", err)
	}

	return nil
}

type passThroughProgress struct {
	Writer     io.Writer
	Total      int64
	Downloaded int64
	OnProgress ProgressFunc
}

func (p *passThroughProgress) Write(b []byte) (int, error) {
	n, err := p.Writer.Write(b)
	p.Downloaded += int64(n)
	if p.OnProgress != nil {
		p.OnProgress(p.Downloaded, p.Total)
	}
	return n, err
}
