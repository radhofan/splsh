package tool

import (
	"os"

	"splsh/internal/platform"
)

type ResolvedPackage struct {
	Name        string
	Version     string
	DownloadURL string
	FileName    string
	SHA256      string
	SubDir      string
}

type Tool interface {
	Name() string
	Aliases() []string
	ResolveVersion(versionSpec string, plat platform.Platform) (*ResolvedPackage, error)
	BinPaths(toolInstallDir string, plat platform.Platform) []string
	EnvVars(toolInstallDir string, plat platform.Platform) map[string]string
}

func directoryExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
