package tool

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"splsh/internal/platform"
)

type NodeTool struct{}

func NewNodeTool() *NodeTool {
	return &NodeTool{}
}

func (n *NodeTool) Name() string {
	return "node"
}

func (n *NodeTool) Aliases() []string {
	return []string{"node", "npm", "npx", "corepack"}
}

type nodeRelease struct {
	Version string   `json:"version"`
	Files   []string `json:"files"`
	LTS     interface{} `json:"lts"`
}

func (n *NodeTool) ResolveVersion(versionSpec string, plat platform.Platform) (*ResolvedPackage, error) {
	spec := strings.TrimPrefix(strings.TrimSpace(versionSpec), "v")

	arch := plat.Arch
	if arch == "amd64" {
		arch = "x64"
	}

	var fileSuffix string
	var expectedFile string

	if plat.IsWindows() {
		fileSuffix = fmt.Sprintf("win-%s-zip", arch)
	} else if plat.IsDarwin() {
		fileSuffix = fmt.Sprintf("osx-%s-tar", arch)
	} else {
		fileSuffix = fmt.Sprintf("linux-%s-tar", arch)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get("https://nodejs.org/dist/index.json")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Node.js releases index: %w", err)
	}
	defer resp.Body.Close()

	var releases []nodeRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return nil, fmt.Errorf("failed to decode Node.js release index: %w", err)
	}

	var matched *nodeRelease
	for i := range releases {
		rel := &releases[i]
		relVer := strings.TrimPrefix(rel.Version, "v")

		// Check file compatibility
		hasFile := false
		for _, f := range rel.Files {
			if strings.EqualFold(f, fileSuffix) || (plat.IsWindows() && f == fmt.Sprintf("win-%s-exe", arch)) {
				hasFile = true
				break
			}
		}
		if !hasFile {
			continue
		}

		if spec == "latest" {
			matched = rel
			break
		}

		if spec == "lts" {
			if ltsStr, ok := rel.LTS.(string); ok && ltsStr != "" {
				matched = rel
				break
			}
			if ltsBool, ok := rel.LTS.(bool); ok && ltsBool {
				matched = rel
				break
			}
			continue
		}

		if relVer == spec || strings.HasPrefix(relVer, spec+".") {
			matched = rel
			break
		}
	}

	if matched == nil {
		return nil, fmt.Errorf("no matching Node.js version found for spec '%s' on %s/%s", versionSpec, plat.OS, plat.Arch)
	}

	cleanVer := strings.TrimPrefix(matched.Version, "v")

	if plat.IsWindows() {
		expectedFile = fmt.Sprintf("node-v%s-win-%s.zip", cleanVer, arch)
	} else if plat.IsDarwin() {
		expectedFile = fmt.Sprintf("node-v%s-darwin-%s.tar.gz", cleanVer, arch)
	} else {
		expectedFile = fmt.Sprintf("node-v%s-linux-%s.tar.gz", cleanVer, arch)
	}

	downloadURL := fmt.Sprintf("https://nodejs.org/dist/v%s/%s", cleanVer, expectedFile)

	sha256Sum := n.fetchSHA256(client, cleanVer, expectedFile)

	return &ResolvedPackage{
		Name:        "node",
		Version:     cleanVer,
		DownloadURL: downloadURL,
		FileName:    expectedFile,
		SHA256:      sha256Sum,
		SubDir:      strings.TrimSuffix(strings.TrimSuffix(expectedFile, ".zip"), ".tar.gz"),
	}, nil
}

func (n *NodeTool) fetchSHA256(client *http.Client, version, targetFile string) string {
	shaURL := fmt.Sprintf("https://nodejs.org/dist/v%s/SHASUMS256.txt", version)
	resp, err := client.Get(shaURL)
	if err != nil || resp.StatusCode != http.StatusOK {
		return ""
	}
	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) >= 2 && parts[1] == targetFile {
			return parts[0]
		}
	}
	return ""
}

func (n *NodeTool) BinPaths(toolInstallDir string, plat platform.Platform) []string {
	var candidates []string

	// Direct check in install dir
	if n.hasNodeBinary(toolInstallDir, plat) {
		candidates = append(candidates, toolInstallDir)
	}

	// Check subdirectories (e.g., node-v24.0.0-win-x64)
	entries, err := os.ReadDir(toolInstallDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				sub := filepath.Join(toolInstallDir, entry.Name())
				if n.hasNodeBinary(sub, plat) {
					candidates = append(candidates, sub)
				}
				binSub := filepath.Join(sub, "bin")
				if n.hasNodeBinary(binSub, plat) {
					candidates = append(candidates, binSub)
				}
			}
		}
	}

	// Unix-style bin dir
	binDir := filepath.Join(toolInstallDir, "bin")
	if n.hasNodeBinary(binDir, plat) {
		candidates = append(candidates, binDir)
	}

	if len(candidates) > 0 {
		return removeDuplicates(candidates)
	}

	return []string{toolInstallDir}
}

func (n *NodeTool) hasNodeBinary(dir string, plat platform.Platform) bool {
	binaryName := plat.ExecutableName("node")
	info, err := os.Stat(filepath.Join(dir, binaryName))
	return err == nil && !info.IsDir()
}

func (n *NodeTool) EnvVars(toolInstallDir string, plat platform.Platform) map[string]string {
	return map[string]string{}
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
	sort.Strings(result)
	return result
}
