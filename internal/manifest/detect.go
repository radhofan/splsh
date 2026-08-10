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

	if nodeVer := detectNode(projectRoot); nodeVer != "" {
		tools["node"] = nodeVer
	}

	if javaVer := detectJava(projectRoot); javaVer != "" {
		tools["java"] = javaVer
	}

	if dotnetVer := detectDotnet(projectRoot); dotnetVer != "" {
		tools["dotnet"] = dotnetVer
	}

	if pythonVer := detectPython(projectRoot); pythonVer != "" {
		tools["python"] = pythonVer
	}

	if len(tools) == 0 {
		tools["node"] = "24"
	}

	return tools
}

func detectNode(root string) string {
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

func detectPython(root string) string {
	for _, fname := range []string{".python-version", "runtime.txt"} {
		path := filepath.Join(root, fname)
		if data, err := os.ReadFile(path); err == nil {
			content := strings.TrimSpace(string(data))
			content = strings.TrimPrefix(content, "python-")
			re := regexp.MustCompile(`\d+\.\d+`)
			if match := re.FindString(content); match != "" {
				return match
			}
		}
	}

	// Check .venv/pyvenv.cfg
	pyvenvCfg := filepath.Join(root, ".venv", "pyvenv.cfg")
	if data, err := os.ReadFile(pyvenvCfg); err == nil {
		re := regexp.MustCompile(`(?:version|version_info)\s*=\s*(\d+\.\d+)`)
		if matches := re.FindStringSubmatch(string(data)); len(matches) > 1 {
			return matches[1]
		}
	}

	pyprojectPath := filepath.Join(root, "pyproject.toml")
	if data, err := os.ReadFile(pyprojectPath); err == nil {
		re := regexp.MustCompile(`requires-python\s*=\s*['"](?:>=|~=|>)?\s*(\d+\.\d+)`)
		if matches := re.FindStringSubmatch(string(data)); len(matches) > 1 {
			return matches[1]
		}
		return "3.12"
	}

	return ""
}
