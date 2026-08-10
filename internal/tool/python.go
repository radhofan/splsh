package tool

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"splsh/internal/platform"
)

type PythonTool struct{}

func NewPythonTool() *PythonTool {
	return &PythonTool{}
}

func (p *PythonTool) Name() string {
	return "python"
}

func (p *PythonTool) Aliases() []string {
	return []string{"python", "pip", "pip3", "venv"}
}

func (p *PythonTool) ResolveVersion(versionSpec string, plat platform.Platform) (*ResolvedPackage, error) {
	ver := strings.TrimPrefix(strings.TrimSpace(versionSpec), "v")
	if ver == "" || ver == "3" || ver == "3.12" {
		ver = "3.12.3"
	}

	fileName := fmt.Sprintf("cpython-%s+20240415-x86_64-pc-windows-msvc-shared-install_only.tar.gz", ver)
	downloadURL := fmt.Sprintf("https://github.com/astral-sh/python-build-standalone/releases/download/20240415/%s", fileName)

	if !plat.IsWindows() {
		fileName = fmt.Sprintf("cpython-%s+20240415-x86_64-unknown-linux-gnu-install_only.tar.gz", ver)
		downloadURL = fmt.Sprintf("https://github.com/astral-sh/python-build-standalone/releases/download/20240415/%s", fileName)
	}

	return &ResolvedPackage{
		Name:        "python",
		Version:     ver,
		DownloadURL: downloadURL,
		FileName:    fileName,
		SubDir:      "python",
	}, nil
}

func (p *PythonTool) BinPaths(toolInstallDir string, plat platform.Platform) []string {
	var res []string

	// Check if project has .venv inside project root
	projectRoot := filepath.Clean(filepath.Join(toolInstallDir, "..", "..", ".."))
	if plat.IsWindows() {
		venvScripts := filepath.Join(projectRoot, ".venv", "Scripts")
		if directoryExists(venvScripts) {
			res = append(res, venvScripts)
		}
	} else {
		venvBin := filepath.Join(projectRoot, ".venv", "bin")
		if directoryExists(venvBin) {
			res = append(res, venvBin)
		}
	}

	if plat.IsWindows() {
		pySub := filepath.Join(toolInstallDir, "python")
		if p.hasPythonBinary(pySub, plat) {
			res = append(res, pySub)
			scriptsDir := filepath.Join(pySub, "Scripts")
			if directoryExists(scriptsDir) {
				res = append(res, scriptsDir)
			}
		}
		if p.hasPythonBinary(toolInstallDir, plat) {
			res = append(res, toolInstallDir)
			scriptsDir := filepath.Join(toolInstallDir, "Scripts")
			if directoryExists(scriptsDir) {
				res = append(res, scriptsDir)
			}
		}
	} else {
		binDir := filepath.Join(toolInstallDir, "python", "bin")
		if p.hasPythonBinary(binDir, plat) {
			res = append(res, binDir)
		}
	}

	if len(res) > 0 {
		return removeDuplicates(res)
	}
	return []string{toolInstallDir}
}

func (p *PythonTool) hasPythonBinary(dir string, plat platform.Platform) bool {
	binaryName := plat.ExecutableName("python")
	info, err := os.Stat(filepath.Join(dir, binaryName))
	return err == nil && !info.IsDir()
}

func (p *PythonTool) EnvVars(toolInstallDir string, plat platform.Platform) map[string]string {
	pyHome := filepath.Join(toolInstallDir, "python")
	if !directoryExists(pyHome) {
		pyHome = toolInstallDir
	}

	return map[string]string{
		"PYTHONHOME": pyHome,
	}
}
