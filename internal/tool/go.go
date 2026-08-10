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

type GoTool struct{}

func NewGoTool() *GoTool {
	return &GoTool{}
}

func (g *GoTool) Name() string {
	return "go"
}

func (g *GoTool) Aliases() []string {
	return []string{"go", "gofmt"}
}

type goRelease struct {
	Version string `json:"version"`
	Files   []struct {
		Filename string `json:"filename"`
		OS       string `json:"os"`
		Arch     string `json:"arch"`
		SHA256   string `json:"sha256"`
		Kind     string `json:"kind"`
	} `json:"files"`
}

func (g *GoTool) ResolveVersion(versionSpec string, plat platform.Platform) (*ResolvedPackage, error) {
	spec := strings.TrimPrefix(strings.TrimSpace(versionSpec), "go")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get("https://go.dev/dl/?mode=json")
	if err != nil {
		return nil, fmt.Errorf("failed to query Go releases API: %w", err)
	}
	defer resp.Body.Close()

	var releases []goRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return nil, fmt.Errorf("failed to decode Go releases API: %w", err)
	}

	var matchedRel *goRelease
	var matchedFile string
	var sha string

	for i := range releases {
		rel := &releases[i]
		verStr := strings.TrimPrefix(rel.Version, "go")

		if spec == "latest" || verStr == spec || strings.HasPrefix(verStr, spec+".") || spec == "" {
			for _, f := range rel.Files {
				if f.Kind == "archive" && f.OS == plat.OS && f.Arch == plat.Arch {
					matchedRel = rel
					matchedFile = f.Filename
					sha = f.SHA256
					break
				}
			}
		}
		if matchedRel != nil {
			break
		}
	}

	if matchedRel == nil {
		if len(releases) > 0 {
			rel := releases[0]
			for _, f := range rel.Files {
				if f.Kind == "archive" && f.OS == plat.OS {
					matchedRel = &rel
					matchedFile = f.Filename
					sha = f.SHA256
					break
				}
			}
		}
	}

	if matchedRel == nil {
		return nil, fmt.Errorf("no Go release found matching version '%s'", versionSpec)
	}

	cleanVer := strings.TrimPrefix(matchedRel.Version, "go")
	downloadURL := fmt.Sprintf("https://go.dev/dl/%s", matchedFile)

	return &ResolvedPackage{
		Name:        "go",
		Version:     cleanVer,
		DownloadURL: downloadURL,
		FileName:    matchedFile,
		SHA256:      sha,
		SubDir:      "go",
	}, nil
}

func (g *GoTool) BinPaths(toolInstallDir string, plat platform.Platform) []string {
	binDir := filepath.Join(toolInstallDir, "go", "bin")
	if g.hasGoBinary(binDir, plat) {
		return []string{binDir}
	}
	binDirDirect := filepath.Join(toolInstallDir, "bin")
	if g.hasGoBinary(binDirDirect, plat) {
		return []string{binDirDirect}
	}
	return []string{toolInstallDir}
}

func (g *GoTool) hasGoBinary(dir string, plat platform.Platform) bool {
	binaryName := plat.ExecutableName("go")
	info, err := os.Stat(filepath.Join(dir, binaryName))
	return err == nil && !info.IsDir()
}

func (g *GoTool) EnvVars(toolInstallDir string, plat platform.Platform) map[string]string {
	goRoot := filepath.Join(toolInstallDir, "go")
	if !directoryExists(goRoot) {
		goRoot = toolInstallDir
	}

	return map[string]string{
		"GOROOT": goRoot,
	}
}
