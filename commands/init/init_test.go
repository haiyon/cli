package initcmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewCommand_MetadataAndFlags(t *testing.T) {
	cmd := NewCommand()

	if cmd.Use != "init [name|path]" {
		t.Fatalf("unexpected use field: %q", cmd.Use)
	}

	requiredFlags := []string{
		"path", "module", "use-mongo", "use-ent", "use-gorm", "db",
		"use-redis", "use-elastic", "use-opensearch", "use-meilisearch",
		"use-kafka", "use-rabbitmq", "use-s3", "use-minio", "use-aliyun",
		"type", "with-grpc", "with-tracing", "with-test", "dry-run", "skip-post", "yes", "output",
	}

	for _, name := range requiredFlags {
		if cmd.Flags().Lookup(name) == nil {
			t.Fatalf("expected init flag %q to exist", name)
		}
	}
}

func TestNewCommand_NoArgsUsesCurrentDirectoryInDryRun(t *testing.T) {
	cmd := NewCommand()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--dry-run"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected init dry-run flow to succeed, got error: %v", err)
	}
	if !strings.Contains(output.String(), "Dry run complete") || !strings.Contains(output.String(), "Target:") {
		t.Fatalf("expected current-directory dry-run output, got %q", output.String())
	}
	if strings.Contains(output.String(), "Use \"init") {
		t.Fatalf("expected generation output instead of help, got %q", output.String())
	}
}

func TestNewCommand_TooManyArgsReturnsFriendlyError(t *testing.T) {
	cmd := NewCommand()
	cmd.SetArgs([]string{"one", "two"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected init command to reject extra arguments")
	}
	if err.Error() != "init requires one application name" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewCommand_ModularDryRunJSON(t *testing.T) {
	cmd := NewCommand()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"product", "--type", "modular", "--dry-run", "--output", "json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected modular dry-run to succeed, got error: %v", err)
	}

	for _, expected := range []string{
		`"project_type": "modular"`,
		`"core/doc.go"`,
		`"biz/doc.go"`,
		`"internal/server/http.go"`,
	} {
		if !strings.Contains(output.String(), expected) {
			t.Fatalf("expected output to contain %s, got %q", expected, output.String())
		}
	}
}

func TestNewCommand_InferredJSONSeparatesPromptFromResult(t *testing.T) {
	project := filepath.Join(t.TempDir(), "project")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatalf("create project directory: %v", err)
	}
	t.Chdir(project)

	cmd := NewCommand()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetIn(strings.NewReader("\n"))
	cmd.SetArgs([]string{".", "--skip-post", "--output", "json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected inferred JSON generation to succeed, got error: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("expected stdout to contain valid JSON, got %q: %v", stdout.String(), err)
	}
	if !strings.Contains(stderr.String(), `Use "project"`) {
		t.Fatalf("expected confirmation prompt on stderr, got %q", stderr.String())
	}
}

func TestNewCommand_CurrentDirectoryGenerationIsInPlace(t *testing.T) {
	root := t.TempDir()
	project := root + "/project"
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatalf("create project directory: %v", err)
	}
	t.Chdir(project)

	cmd := NewCommand()
	cmd.SetArgs([]string{".", "--yes", "--skip-post"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected in-place initialization to succeed, got error: %v", err)
	}
	for _, path := range []string{"go.mod", "cmd/project/main.go", "config.yaml"} {
		if _, err := os.Stat(project + "/" + path); err != nil {
			t.Fatalf("expected generated file %q: %v", path, err)
		}
	}
}

func TestNewCommand_CurrentDirectoryConflictsAreRejected(t *testing.T) {
	project := filepath.Join(t.TempDir(), "project")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatalf("create project directory: %v", err)
	}
	t.Chdir(project)
	existing := []byte("preserve this file")
	if err := os.WriteFile("config.yaml", existing, 0644); err != nil {
		t.Fatalf("create existing configuration: %v", err)
	}

	cmd := NewCommand()
	cmd.SetArgs([]string{".", "--yes", "--skip-post"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected in-place initialization to reject existing files")
	}
	if !strings.Contains(err.Error(), "config.yaml") {
		t.Fatalf("expected conflict to identify config.yaml, got: %v", err)
	}
	content, readErr := os.ReadFile("config.yaml")
	if readErr != nil {
		t.Fatalf("read existing configuration: %v", readErr)
	}
	if string(content) != string(existing) {
		t.Fatalf("existing configuration was modified: %q", content)
	}
}
