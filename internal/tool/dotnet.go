package tool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"splsh/internal/platform"
)

type DotnetTool struct{}

func NewDotnetTool() *DotnetTool {
	return &DotnetTool{}
}

func (d *DotnetTool) Name() string {
	return "dotnet"
}

func (d *DotnetTool) Aliases() []string {
	return []string{"dotnet"}
}

type dotnetReleaseIndex struct {
	ReleasesIndex []struct {
		ChannelVersion string `json:"channel-version"`
		LatestSdk      string `json:"latest-sdk"`
		SupportPhase   string `json:"support-phase"`
	} `json:"releases-index"`
}

func (d *DotnetTool) ResolveVersion(versionSpec string, plat platform.Platform) (*ResolvedPackage, error) {
	spec := strings.TrimPrefix(strings.TrimSpace(versionSpec), "v")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get("https://raw.githubusercontent.com/dotnet/core/main/release-notes/releases-index.json")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch .NET releases index: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	bodyBytes = bytes.TrimPrefix(bodyBytes, []byte("\xef\xbb\xbf"))

	var index dotnetReleaseIndex
	if err := json.Unmarshal(bodyBytes, &index); err != nil {
		return nil, fmt.Errorf("failed to decode .NET release index: %w", err)
	}

	var targetSdkVer string
	for _, rel := range index.ReleasesIndex {
		if rel.ChannelVersion == spec || strings.HasPrefix(rel.ChannelVersion, spec) {
			targetSdkVer = rel.LatestSdk
			break
		}
	}

	if targetSdkVer == "" {
		if len(index.ReleasesIndex) > 0 {
			targetSdkVer = index.ReleasesIndex[0].LatestSdk
		} else {
			targetSdkVer = "8.0.406"
		}
	}

	arch := plat.Arch
	if arch == "amd64" {
		arch = "x64"
	}

	var fileName string
	var downloadURL string

	if plat.IsWindows() {
		fileName = fmt.Sprintf("dotnet-sdk-%s-win-%s.zip", targetSdkVer, arch)
	} else if plat.IsDarwin() {
		fileName = fmt.Sprintf("dotnet-sdk-%s-osx-%s.tar.gz", targetSdkVer, arch)
	} else {
		fileName = fmt.Sprintf("dotnet-sdk-%s-linux-%s.tar.gz", targetSdkVer, arch)
	}

	downloadURL = fmt.Sprintf("https://dotnetcli.azureedge.net/dotnet/Sdk/%s/%s", targetSdkVer, fileName)

	return &ResolvedPackage{
		Name:        "dotnet",
		Version:     targetSdkVer,
		DownloadURL: downloadURL,
		FileName:    fileName,
		SubDir:      "",
	}, nil
}

func (d *DotnetTool) BinPaths(toolInstallDir string, plat platform.Platform) []string {
	if d.hasDotnetBinary(toolInstallDir, plat) {
		return []string{toolInstallDir}
	}
	return []string{toolInstallDir}
}

func (d *DotnetTool) hasDotnetBinary(dir string, plat platform.Platform) bool {
	binaryName := plat.ExecutableName("dotnet")
	info, err := os.Stat(filepath.Join(dir, binaryName))
	return err == nil && !info.IsDir()
}

func (d *DotnetTool) EnvVars(toolInstallDir string, plat platform.Platform) map[string]string {
	return map[string]string{
		"DOTNET_ROOT": toolInstallDir,
	}
}
