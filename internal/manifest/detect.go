package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func DetectTools(projectRoot string) map[string]string {
	tools := make(map[string]string)

	// 1. Detect Node.js
	if nodeVer := detectNode(projectRoot); nodeVer != "" {
		tools["node"] = nodeVer
	}

	// 2. Detect Java
	if javaVer := detectJava(projectRoot); javaVer != "" {
		tools["java"] = javaVer
	}

	// 3. Detect .NET
	if dotnetVer := detectDotnet(projectRoot); dotnetVer != "" {
		tools["dotnet"] = dotnetVer
	}

	if len(tools) == 0 {
		tools["node"] = "24"
	}

	return tools
}

func detectNode(root string) string {
	// Check .nvmrc or .node-version
	for _, fname := range []string{".nvmrc", ".node-version"} {
		path := filepath.Join(root, fname)
		if data, err := os.ReadFile(path); err == nil {
			ver := strings.TrimSpace(string(data))
			ver = strings.TrimPrefix(ver, "v")
			if ver != "" {
				return ver
			}
		}
	}

	// Check package.json engines
	pkgPath := filepath.Join(root, "package.json")
	if data, err := os.ReadFile(pkgPath); err == nil {
		var pkg struct {
			Engines struct {
				Node string `json:"node"`
			} `json:"engines"`
		}
		if err := json.Unmarshal(data, &pkg); err == nil && pkg.Engines.Node != "" {
			re := regexp.MustCompile(`\d+`)
			if match := re.FindString(pkg.Engines.Node); match != "" {
				return match
			}
		}
		return "24"
	}

	return ""
}

func detectJava(root string) string {
	for _, fname := range []string{".java-version", "pom.xml", "build.gradle"} {
		path := filepath.Join(root, fname)
		if data, err := os.ReadFile(path); err == nil {
			content := string(data)
			re := regexp.MustCompile(`(?:<java\.version>|sourceCompatibility\s*=\s*['"]?|JAVA_VERSION\s*=\s*)([0-9]+)`)
			if matches := re.FindStringSubmatch(content); len(matches) > 1 {
				return matches[1]
			}
			return "21"
		}
	}
	return ""
}

func detectDotnet(root string) string {
	// Check global.json
	globalJson := filepath.Join(root, "global.json")
	if data, err := os.ReadFile(globalJson); err == nil {
		var g struct {
			Sdk struct {
				Version string `json:"version"`
			} `json:"sdk"`
		}
		if err := json.Unmarshal(data, &g); err == nil && g.Sdk.Version != "" {
			return g.Sdk.Version
		}
	}

	// Check *.csproj
	entries, err := os.ReadDir(root)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".csproj") {
				if data, err := os.ReadFile(filepath.Join(root, entry.Name())); err == nil {
					re := regexp.MustCompile(`<TargetFramework>net([0-9]+)\.`)
					if matches := re.FindStringSubmatch(string(data)); len(matches) > 1 {
						return matches[1]
					}
					return "10"
				}
			}
		}
	}

	return ""
}
