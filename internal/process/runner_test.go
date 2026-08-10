package process

import (
	"runtime"
	"testing"
)

func TestRunnerSimple(t *testing.T) {
	runner := NewRunner()

	cmd := "go"
	args := []string{"version"}
	if runtime.GOOS == "windows" {
		cmd = "cmd"
		args = []string{"/c", "echo", "splsh"}
	}

	exitCode, err := runner.Run(cmd, args, nil, nil, "")
	if err != nil {
		t.Fatalf("unexpected error running command: %v", err)
	}

	if exitCode != 0 {
		t.Errorf("expected exit code 0, got %d", exitCode)
	}
}
