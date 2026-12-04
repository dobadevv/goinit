package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

//go:embed all:templates
var templates embed.FS

const templateRoot = "templates"

// Tool versions pinned to what the templates were verified against.
const (
	swagTool    = "github.com/swaggo/swag/cmd/swag@v1.16.6"
	mockgenTool = "go.uber.org/mock/mockgen@v0.6.0"
)

var (
	errInvalidName      = errors.New("name must start with a lowercase letter and contain only a-z, 0-9, '-' or '_'")
	errUnknownGoVersion = errors.New("cannot parse go version")
	errMissingTool      = errors.New("required tool not found in PATH")

	namePattern      = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	goVersionPattern = regexp.MustCompile(`^go(\d+\.\d+)`)
)

type templateData struct {
	Module    string
	Name      string
	GoVersion string
}

type renderParams struct {
	Dir  string
	Data templateData
}

type generateParams struct {
	Module string
	Dir    string
	Log    func(format string, args ...any)
}

type command struct {
	name string
	args []string
}

// generate creates a new project in params.Dir and runs the toolchain over it.
func generate(params generateParams) error {
	name := filepath.Base(params.Dir)
	if err := validateName(name); err != nil {
		return err
	}
	if strings.TrimSpace(params.Module) == "" {
		return errors.New("module path is required")
	}
	for _, tool := range []string{"go", "sqlc", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%w: %s", errMissingTool, tool)
		}
	}
	goVersion, err := localGoVersion()
	if err != nil {
		return err
	}

	params.Log("rendering templates into %s", params.Dir)
	if err := render(renderParams{Dir: params.Dir, Data: templateData{Module: params.Module, Name: name, GoVersion: goVersion}}); err != nil {
		return err
	}
	for _, c := range postGenerateCommands(params.Module) {
		params.Log("running %s %s", c.name, strings.Join(c.args, " "))
		if err := run(params.Dir, c); err != nil {
			return err
		}
	}
	return nil
}

func postGenerateCommands(module string) []command {
	return []command{
		{"go", []string{"mod", "init", module}},
		{"go", []string{"get", "-tool", swagTool, mockgenTool}},
		{"sqlc", []string{"generate"}},
		// -e: docs/ and mock packages do not exist yet; resolve the external imports first.
		{"go", []string{"mod", "tidy", "-e"}},
		{"go", []string{"generate", "./..."}},
		{"go", []string{"tool", "swag", "init", "-g", "cmd/api/main.go", "-o", "docs", "--outputTypes", "go,json,yaml"}},
		{"go", []string{"mod", "tidy"}},
		{"git", []string{"init", "--quiet"}},
	}
}

func run(dir string, c command) error {
	cmd := exec.Command(c.name, c.args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w\n%s", c.name, strings.Join(c.args, " "), err, out)
	}
	return nil
}

// render writes every embedded template into dir, which must not exist yet.
func render(params renderParams) error {
	if err := os.MkdirAll(filepath.Dir(params.Dir), 0o755); err != nil {
		return fmt.Errorf("create parent directory: %w", err)
	}
	// Mkdir (not MkdirAll) fails on an existing directory, so nothing is ever overwritten.
	if err := os.Mkdir(params.Dir, 0o755); err != nil {
		return fmt.Errorf("create project directory: %w", err)
	}
	err := fs.WalkDir(templates, templateRoot, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return renderFile(params, name)
	})
	if err != nil {
		// The directory was created above, so removing it only discards our own partial output.
		return errors.Join(err, os.RemoveAll(params.Dir))
	}
	return nil
}

func renderFile(params renderParams, name string) error {
	rel := strings.TrimSuffix(strings.TrimPrefix(name, templateRoot+"/"), ".tmpl")
	tmpl, err := template.New(path.Base(name)).Option("missingkey=error").ParseFS(templates, name)
	if err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}
	var out strings.Builder
	if err := tmpl.Execute(&out, params.Data); err != nil {
		return fmt.Errorf("execute %s: %w", name, err)
	}

	target := filepath.Join(params.Dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("create directory for %s: %w", rel, err)
	}
	mode := os.FileMode(0o644)
	if strings.HasSuffix(rel, ".sh") {
		mode = 0o755
	}
	if err := os.WriteFile(target, []byte(out.String()), mode); err != nil {
		return fmt.Errorf("write %s: %w", rel, err)
	}
	return nil
}

func validateName(name string) error {
	if !namePattern.MatchString(name) {
		return fmt.Errorf("%w: %q", errInvalidName, name)
	}
	return nil
}

func localGoVersion() (string, error) {
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		return "", fmt.Errorf("go env GOVERSION: %w", err)
	}
	return parseGoVersion(string(out))
}

// parseGoVersion turns "go1.27.4" into "1.27", the tag used for the golang Docker image.
func parseGoVersion(raw string) (string, error) {
	match := goVersionPattern.FindStringSubmatch(strings.TrimSpace(raw))
	if match == nil {
		return "", fmt.Errorf("%w: %q", errUnknownGoVersion, raw)
	}
	return match[1], nil
}
