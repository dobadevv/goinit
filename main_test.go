package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCLI_InvalidUsage_ReturnsExitCode2(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
	}{
		{name: "no arguments", args: nil},
		{name: "missing module", args: []string{"myapp"}},
		{name: "missing name", args: []string{"-module", "github.com/acme/myapp"}},
		{name: "too many names", args: []string{"-module", "m", "a", "b"}},
		{name: "unknown flag", args: []string{"-nope", "myapp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var stderr bytes.Buffer
			if code := runCLI(tt.args, &stderr); code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if !strings.Contains(stderr.String(), "usage: goinit") {
				t.Errorf("stderr missing usage: %q", stderr.String())
			}
		})
	}
}

func TestRunCLI_InvalidName_ReturnsExitCode1WithoutCreatingDir(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "Bad Name")
	var stderr bytes.Buffer

	code := runCLI([]string{"-module", "m", dir}, &stderr)

	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("directory was created for an invalid name")
	}
}
