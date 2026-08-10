package process

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Runner struct{}

func NewRunner() *Runner {
	return &Runner{}
}

func (r *Runner) Run(targetCmd string, args []string, binPaths []string, envList []string, workDir string) (int, error) {
	resolvedCmd, resolvedArgs := r.resolveCommand(targetCmd, args, binPaths)

	cmd := exec.Command(resolvedCmd, resolvedArgs...)
	cmd.Dir = workDir
	cmd.Env = envList
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode(), nil
		}
		return 1, fmt.Errorf("failed to run command %s: %w", targetCmd, err)
	}

	return 0, nil
}

func (r *Runner) resolveCommand(targetCmd string, args []string, binPaths []string) (string, []string) {
	isWindows := runtime.GOOS == "windows"

	for _, binDir := range binPaths {
		if isWindows {
			// Bypass cmd.exe batch wrapper for npm/npx on Windows to eliminate "Terminate batch job (Y/N)?" prompts
			if strings.EqualFold(targetCmd, "npm") {
				npmCli := filepath.Join(binDir, "node_modules", "npm", "bin", "npm-cli.js")
				nodeExe := filepath.Join(binDir, "node.exe")
				if fileExists(npmCli) && fileExists(nodeExe) {
					return nodeExe, append([]string{npmCli}, args...)
				}
			}
			if strings.EqualFold(targetCmd, "npx") {
				npxCli := filepath.Join(binDir, "node_modules", "npm", "bin", "npx-cli.js")
				nodeExe := filepath.Join(binDir, "node.exe")
				if fileExists(npxCli) && fileExists(nodeExe) {
					return nodeExe, append([]string{npxCli}, args...)
				}
			}
			if strings.EqualFold(targetCmd, "pip") || strings.EqualFold(targetCmd, "pip3") {
				pipExe := filepath.Join(binDir, platExecutable("pip"))
				if fileExists(pipExe) {
					return pipExe, args
				}
				pyExe := filepath.Join(binDir, platExecutable("python"))
				if fileExists(pyExe) {
					return pyExe, append([]string{"-m", "pip"}, args...)
				}
				// Check parent python dir
				parentPyExe := filepath.Join(binDir, "..", platExecutable("python"))
				if fileExists(parentPyExe) {
					return parentPyExe, append([]string{"-m", "pip"}, args...)
				}
			}

			extensions := []string{"", ".exe", ".cmd", ".bat"}
			for _, ext := range extensions {
				cand := filepath.Join(binDir, targetCmd+ext)
				if info, err := os.Stat(cand); err == nil && !info.IsDir() {
					if strings.HasSuffix(strings.ToLower(cand), ".cmd") || strings.HasSuffix(strings.ToLower(cand), ".bat") {
						cmdArgs := append([]string{"/c", cand}, args...)
						return "cmd.exe", cmdArgs
					}
					return cand, args
				}
			}
		} else {
			cand := filepath.Join(binDir, targetCmd)
			if info, err := os.Stat(cand); err == nil && !info.IsDir() {
				return cand, args
			}
		}
	}

	if isWindows {
		lower := strings.ToLower(targetCmd)
		if strings.HasSuffix(lower, ".cmd") || strings.HasSuffix(lower, ".bat") {
			cmdArgs := append([]string{"/c", targetCmd}, args...)
			return "cmd.exe", cmdArgs
		}
	}

	return targetCmd, args
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func platExecutable(name string) string {
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(name), ".exe") {
		return name + ".exe"
	}
	return name
}
