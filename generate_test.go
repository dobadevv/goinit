package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRender_WritesEveryTemplateWithValuesSubstituted(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "myapp")

	err := render(renderParams{Dir: dir, Data: templateData{Module: "github.com/acme/myapp", Name: "myapp", GoVersion: "1.27"}})
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	count := 0
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		count++
		if strings.HasSuffix(path, ".tmpl") {
			t.Errorf("%s: .tmpl suffix not stripped", path)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, leftover := range []string{"{{", "example.com/example", "<no value>"} {
			if strings.Contains(string(body), leftover) {
				t.Errorf("%s: contains %q", path, leftover)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if count == 0 {
		t.Fatal("no files rendered")
	}

	assertFileContains(t, filepath.Join(dir, "cmd/api/main.go"), `"github.com/acme/myapp/internal/server"`)
	assertFileContains(t, filepath.Join(dir, "Dockerfile"), "golang:1.27-alpine")
	assertFileContains(t, filepath.Join(dir, "docker-compose.yaml"), "POSTGRES_DB:-myapp}")
	assertFileContains(t, filepath.Join(dir, ".gitignore"), ".env")
}

func TestRender_SkipsGeneratedAndModuleFiles(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "myapp")
	if err := render(renderParams{Dir: dir, Data: templateData{Module: "m", Name: "myapp", GoVersion: "1.27"}}); err != nil {
		t.Fatalf("render: %v", err)
	}

	for _, rel := range []string{"go.mod", "go.sum", ".env", "docs", "internal/repository/db.go", "internal/repository/models.go", "internal/service/mock"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s should not be rendered (stat err: %v)", rel, err)
		}
	}
}

func TestRender_ShellScriptsAreExecutable(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "myapp")
	if err := render(renderParams{Dir: dir, Data: templateData{Module: "m", Name: "myapp", GoVersion: "1.27"}}); err != nil {
		t.Fatalf("render: %v", err)
	}

	info, err := os.Stat(filepath.Join(dir, "scripts/smoke.sh"))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("smoke.sh mode = %v, want executable", info.Mode().Perm())
	}
}

func TestRender_ExistingDirectory_ReturnsErrAndKeepsContent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	keep := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(keep, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := render(renderParams{Dir: dir, Data: templateData{Module: "m", Name: "x", GoVersion: "1.27"}})

	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("err = %v, want fs.ErrExist", err)
	}
	assertFileContains(t, keep, "mine")
	if _, err := os.Stat(filepath.Join(dir, "Makefile")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Makefile written into existing directory")
	}
}

func TestValidateName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "lowercase", input: "myapp"},
		{name: "with dash and digits", input: "my-app2"},
		{name: "with underscore", input: "my_app"},
		{name: "empty", input: "", wantErr: true},
		{name: "uppercase", input: "MyApp", wantErr: true},
		{name: "leading digit", input: "1app", wantErr: true},
		{name: "space", input: "my app", wantErr: true},
		{name: "dot", input: ".", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateName(tt.input)
			if tt.wantErr {
				if !errors.Is(err, errInvalidName) {
					t.Fatalf("err = %v, want errInvalidName", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
		})
	}
}

func TestParseGoVersion(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "patch release", input: "go1.27.4\n", want: "1.27"},
		{name: "minor only", input: "go1.28", want: "1.28"},
		{name: "release candidate", input: "go1.28rc1", want: "1.28"},
		{name: "garbage", input: "devel", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseGoVersion(tt.input)
			if tt.wantErr {
				if !errors.Is(err, errUnknownGoVersion) {
					t.Fatalf("err = %v, want errUnknownGoVersion", err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func assertFileContains(t *testing.T, path, want string) {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if !strings.Contains(string(body), want) {
		t.Errorf("%s does not contain %q", path, want)
	}
}
