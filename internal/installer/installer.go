package installer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"splsh/internal/downloader"
	"splsh/internal/extractor"
	"splsh/internal/platform"
	"splsh/internal/project"
	"splsh/internal/tool"
)

type Installer struct {
	Project    *project.Project
	Registry   *tool.Registry
	Downloader *downloader.Downloader
	Platform   platform.Platform
	Writer     io.Writer
}

func New(p *project.Project) *Installer {
	return &Installer{
		Project:    p,
		Registry:   tool.DefaultRegistry,
		Downloader: downloader.New(),
		Platform:   platform.Current(),
		Writer:     os.Stdout,
	}
}

func (inst *Installer) InstallTool(toolName, versionSpec string) error {
	return inst.installToolInternal(toolName, versionSpec, false)
}

func (inst *Installer) EnsureInstalled(toolName, versionSpec string) error {
	return inst.installToolInternal(toolName, versionSpec, true)
}

func (inst *Installer) installToolInternal(toolName, versionSpec string, silentIfInstalled bool) error {
	t, err := inst.Registry.Get(toolName)
	if err != nil {
		return err
	}

	installDir := filepath.Join(inst.Project.ToolsDir(), t.Name(), versionSpec)

	// Quick check if already installed with resolved directory
	binPaths := t.BinPaths(installDir, inst.Platform)
	if len(binPaths) > 0 && directoryExists(installDir) && hasAnyFiles(binPaths) {
		if !silentIfInstalled {
			fmt.Fprintf(inst.Writer, "[splsh] %s %s is already installed at %s\n", t.Name(), versionSpec, installDir)
		}
		return nil
	}

	if !silentIfInstalled {
		fmt.Fprintf(inst.Writer, "[splsh] Resolving %s %s...\n", t.Name(), versionSpec)
	}

	pkg, err := t.ResolveVersion(versionSpec, inst.Platform)
	if err != nil {
		return fmt.Errorf("failed to resolve %s %s: %w", toolName, versionSpec, err)
	}

	installDir = filepath.Join(inst.Project.ToolsDir(), t.Name(), pkg.Version)

	// Check resolved version directory
	binPaths = t.BinPaths(installDir, inst.Platform)
	if len(binPaths) > 0 && directoryExists(installDir) && hasAnyFiles(binPaths) {
		if !silentIfInstalled {
			fmt.Fprintf(inst.Writer, "[splsh] %s %s is already installed at %s\n", t.Name(), pkg.Version, installDir)
		}
		return nil
	}

	downloadPath := filepath.Join(inst.Project.DownloadsDir(), pkg.FileName)

	if !fileExists(downloadPath) {
		fmt.Fprintf(inst.Writer, "[splsh] Downloading %s from %s...\n", pkg.FileName, pkg.DownloadURL)
		var lastPercent int = -1
		err := inst.Downloader.Download(pkg.DownloadURL, downloadPath, pkg.SHA256, func(downloaded, total int64) {
			if total > 0 {
				percent := int((float64(downloaded) / float64(total)) * 100)
				if percent%20 == 0 && percent != lastPercent {
					fmt.Fprintf(inst.Writer, "[splsh] Download progress: %d%%\n", percent)
					lastPercent = percent
				}
			}
		})
		if err != nil {
			return fmt.Errorf("failed to download package: %w", err)
		}
	} else {
		fmt.Fprintf(inst.Writer, "[splsh] Using cached download %s\n", pkg.FileName)
	}

	fmt.Fprintf(inst.Writer, "[splsh] Extracting to %s...\n", installDir)
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return fmt.Errorf("failed to create install dir %s: %w", installDir, err)
	}

	if err := extractor.Extract(downloadPath, installDir); err != nil {
		os.RemoveAll(installDir)
		return fmt.Errorf("failed to extract package: %w", err)
	}

	fmt.Fprintf(inst.Writer, "[splsh] Provisioned %s %s successfully.\n", t.Name(), pkg.Version)
	return nil
}

func directoryExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func hasAnyFiles(paths []string) bool {
	for _, p := range paths {
		entries, err := os.ReadDir(p)
		if err == nil && len(entries) > 0 {
			return true
		}
	}
	return false
}
