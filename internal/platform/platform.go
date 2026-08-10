package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Platform struct {
	OS   string
	Arch string
}

func Current() Platform {
	return Platform{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}
}

func (p Platform) IsWindows() bool {
	return p.OS == "windows"
}

func (p Platform) IsDarwin() bool {
	return p.OS == "darwin"
}

func (p Platform) IsLinux() bool {
	return p.OS == "linux"
}

func (p Platform) PathSeparator() string {
	return string(os.PathListSeparator)
}

func (p Platform) ExecutableName(name string) string {
	if p.IsWindows() {
		if !strings.HasSuffix(strings.ToLower(name), ".exe") &&
			!strings.HasSuffix(strings.ToLower(name), ".cmd") &&
			!strings.HasSuffix(strings.ToLower(name), ".bat") {
			return name + ".exe"
		}
	}
	return name
}

func (p Platform) ArchiveExtension() string {
	if p.IsWindows() {
		return ".zip"
	}
	return ".tar.gz"
}

func JoinPathList(paths []string) string {
	return strings.Join(paths, string(filepath.ListSeparator))
}
