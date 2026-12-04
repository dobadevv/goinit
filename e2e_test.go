package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Runs the real toolchain (go, sqlc, git) and needs network for go mod tidy; skipped with -short.
func TestGenerate_GeneratedProjectBuildsVetsAndPassesTests(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end generation skipped in -short mode")
	}
	dir := filepath.Join(t.TempDir(), "myapp")

	err := generate(generateParams{Module: "github.com/acme/myapp", Dir: dir, Log: t.Logf})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	for _, args := range [][]string{
		{"build", "./..."},
		{"vet", "./..."},
		{"test", "./..."},
	} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
	assertFileContains(t, filepath.Join(dir, "go.mod"), "module github.com/acme/myapp")
	assertFileContains(t, filepath.Join(dir, "docs/swagger.json"), `"/auth/login"`)
	assertFileContains(t, filepath.Join(dir, "internal/repository/models.go"), "type RefreshToken struct")
	assertFileContains(t, filepath.Join(dir, "internal/service/mock/mock_dependencies.go"), "MockUserRepository")
	if out, err := exec.Command("git", "-C", dir, "rev-parse", "--git-dir").CombinedOutput(); err != nil {
		t.Fatalf("git repo not initialised: %v\n%s", err, out)
	}
}
