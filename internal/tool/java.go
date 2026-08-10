package tool

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"splsh/internal/platform"
)

type JavaTool struct{}

func NewJavaTool() *JavaTool {
	return &JavaTool{}
}

func (j *JavaTool) Name() string {
	return "java"
}

func (j *JavaTool) Aliases() []string {
	return []string{"java", "javac", "jar", "javap"}
}

type adoptiumRelease struct {
	Binaries []struct {
		Package struct {
			Name     string `json:"name"`
			Link     string `json:"link"`
			Checksum string `json:"checksum"`
		} `json:"package"`
	} `json:"binaries"`
	VersionData struct {
		SemVer string `json:"semver"`
	} `json:"version_data"`
}

func (j *JavaTool) ResolveVersion(versionSpec string, plat platform.Platform) (*ResolvedPackage, error) {
	featureVer := strings.TrimPrefix(strings.TrimSpace(versionSpec), "v")
	if idx := strings.Index(featureVer, "."); idx != -1 {
		featureVer = featureVer[:idx]
	}

	arch := plat.Arch
	if arch == "amd64" {
		arch = "x64"
	}

	osName := plat.OS
	if osName == "darwin" {
		osName = "mac"
	}

	apiUrl := fmt.Sprintf("https://api.adoptium.net/v3/assets/feature_releases/%s/ga?architecture=%s&image_type=jdk&os=%s&vendor=eclipse", featureVer, arch, osName)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(apiUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to query Adoptium API for Java %s: %w", versionSpec, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Adoptium API returned status %s for Java %s", resp.Status, versionSpec)
	}

	var releases []adoptiumRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil || len(releases) == 0 {
		return nil, fmt.Errorf("failed to decode Java release data: %w", err)
	}

	rel := releases[0]
	if len(rel.Binaries) == 0 {
		return nil, fmt.Errorf("no binary package found in Adoptium release data")
	}

	pkgData := rel.Binaries[0].Package
	verStr := rel.VersionData.SemVer
	if verStr == "" {
		verStr = featureVer
	}

	return &ResolvedPackage{
		Name:        "java",
		Version:     verStr,
		DownloadURL: pkgData.Link,
		FileName:    pkgData.Name,
		SHA256:      pkgData.Checksum,
		SubDir:      strings.TrimSuffix(strings.TrimSuffix(pkgData.Name, ".zip"), ".tar.gz"),
	}, nil
}

func (j *JavaTool) BinPaths(toolInstallDir string, plat platform.Platform) []string {
	var candidates []string

	binDir := filepath.Join(toolInstallDir, "bin")
	if j.hasJavaBinary(binDir, plat) {
		candidates = append(candidates, binDir)
	}

	entries, err := os.ReadDir(toolInstallDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				subBin := filepath.Join(toolInstallDir, entry.Name(), "bin")
				if j.hasJavaBinary(subBin, plat) {
					candidates = append(candidates, subBin)
				}
			}
		}
	}

	if len(candidates) > 0 {
		return removeDuplicates(candidates)
	}

	return []string{toolInstallDir}
}

func (j *JavaTool) hasJavaBinary(dir string, plat platform.Platform) bool {
	binaryName := plat.ExecutableName("java")
	info, err := os.Stat(filepath.Join(dir, binaryName))
	return err == nil && !info.IsDir()
}

func (j *JavaTool) EnvVars(toolInstallDir string, plat platform.Platform) map[string]string {
	jdkRoot := toolInstallDir
	entries, err := os.ReadDir(toolInstallDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				subBin := filepath.Join(toolInstallDir, entry.Name(), "bin")
				if j.hasJavaBinary(subBin, plat) {
					jdkRoot = filepath.Join(toolInstallDir, entry.Name())
					break
				}
			}
		}
	}

	return map[string]string{
		"JAVA_HOME": jdkRoot,
	}
}
