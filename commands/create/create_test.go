package create

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureOutput(t *testing.T, fn func() error) error {
	t.Helper()

	originalStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}

	os.Stdout = writer
	runErr := fn()

	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close pipe writer: %v", err)
	}
	os.Stdout = originalStdout

	if _, err := io.Copy(io.Discard, reader); err != nil {
		t.Fatalf("failed to drain stdout: %v", err)
	}
	if err := reader.Close(); err != nil {
		t.Fatalf("failed to close pipe reader: %v", err)
	}

	return runErr
}

func TestNewCommand_HasExpectedSubcommandsAndFlags(t *testing.T) {
	cmd := NewCommand()

	expectedSubcommands := map[string]bool{
		"core":     false,
		"biz":      false,
		"business": false,
		"plugin":   false,
	}

	for _, sub := range cmd.Commands() {
		if _, ok := expectedSubcommands[sub.Name()]; ok {
			expectedSubcommands[sub.Name()] = true
		}
	}

	for name, found := range expectedSubcommands {
		if !found {
			t.Fatalf("expected subcommand %q to be registered", name)
		}
	}

	requiredFlags := []string{
		"path", "module", "use-mongo", "use-ent", "use-gorm", "db",
		"use-redis", "use-elastic", "use-opensearch", "use-meilisearch",
		"use-kafka", "use-rabbitmq", "use-s3", "use-minio", "use-aliyun",
		"with-grpc", "with-tracing", "with-test", "with-cmd", "group",
		"dry-run", "skip-post", "yes", "output",
	}

	for _, flagName := range requiredFlags {
		if cmd.Flags().Lookup(flagName) == nil {
			t.Fatalf("expected flag %q to exist", flagName)
		}
	}
}

func TestCreateSubcommandsHaveGenerationFlags(t *testing.T) {
	cmd := NewCommand()
	for _, name := range []string{"core", "biz", "business", "plugin"} {
		sub, _, err := cmd.Find([]string{name})
		if err != nil {
			t.Fatalf("failed to find %s subcommand: %v", name, err)
		}
		for _, flagName := range []string{"path", "module", "with-cmd", "group", "dry-run", "skip-post", "yes", "output"} {
			if sub.Flags().Lookup(flagName) == nil {
				t.Fatalf("expected %s subcommand to include flag %q", name, flagName)
			}
		}
	}
}

func TestCreateKnownTypeWithSingleArgumentShowsHelp(t *testing.T) {
	cmd := NewCommand()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := cmd.RunE(cmd, []string{"core"}); err != nil {
		t.Fatalf("expected help flow to succeed, got error: %v", err)
	}
	if output.Len() == 0 {
		t.Fatal("expected help output for known type input")
	}
}

func TestCreateNoArgsUsesCurrentDirectoryInDryRun(t *testing.T) {
	cmd := NewCommand()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--dry-run"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected create dry-run flow to succeed, got error: %v", err)
	}
	if !strings.Contains(output.String(), "Dry run complete") || !strings.Contains(output.String(), "Module:") {
		t.Fatalf("expected current-directory dry-run output, got %q", output.String())
	}
	if strings.Contains(output.String(), "Use \"create") {
		t.Fatalf("expected generation output instead of help, got %q", output.String())
	}
}

func TestCreateTooManyArgsReturnsFriendlyError(t *testing.T) {
	cmd := NewCommand()
	cmd.SetArgs([]string{"one", "two", "three"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected create command to reject extra arguments")
	}
	if err.Error() != "create accepts an extension name or type and name" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateTypedCommandNoArgsUsesCurrentDirectoryInDryRun(t *testing.T) {
	cmd := NewCommand()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"core", "--dry-run"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected typed create dry-run flow to succeed, got error: %v", err)
	}
	if !strings.Contains(output.String(), "Dry run complete") || !strings.Contains(output.String(), "Target:") {
		t.Fatalf("expected typed create dry-run output, got %q", output.String())
	}
	if strings.Contains(output.String(), "Use \"create") {
		t.Fatalf("expected generation output instead of help, got %q", output.String())
	}
}

func TestCreateTypedCommandTooManyArgsReturnsFriendlyError(t *testing.T) {
	cmd := NewCommand()
	cmd.SetArgs([]string{"core", "one", "two"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected typed create command to reject extra arguments")
	}
	if err.Error() != "core requires one extension name" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateDirectGeneration(t *testing.T) {
	tmpDir := t.TempDir()
	cmd := NewCommand()
	cmd.SetArgs([]string{"sampleext", "--path", tmpDir, "--skip-post"})

	if err := captureOutput(t, cmd.Execute); err != nil {
		t.Fatalf("direct create command failed: %v", err)
	}

	base := filepath.Join(tmpDir, "sampleext")
	expectedFiles := []string{
		filepath.Join(base, "sampleext.go"),
		filepath.Join(base, "data/data.go"),
		filepath.Join(base, "handler/provider.go"),
		filepath.Join(base, "service/provider.go"),
	}

	for _, file := range expectedFiles {
		if _, err := os.Stat(file); err != nil {
			t.Fatalf("expected generated file %q, got error: %v", file, err)
		}
	}
}

func TestCreateCustomDirectoryGeneration(t *testing.T) {
	tmpDir := t.TempDir()
	cmd := NewCommand()
	cmd.SetArgs([]string{"customdir", "sampleext", "--path", tmpDir, "--with-test", "--skip-post"})

	if err := captureOutput(t, cmd.Execute); err != nil {
		t.Fatalf("custom create command failed: %v", err)
	}

	base := filepath.Join(tmpDir, "customdir", "sampleext")
	expectedFiles := []string{
		filepath.Join(base, "sampleext.go"),
		filepath.Join(base, "tests/ext_test.go"),
		filepath.Join(base, "tests/handler_test.go"),
		filepath.Join(base, "tests/service_test.go"),
	}

	for _, file := range expectedFiles {
		if _, err := os.Stat(file); err != nil {
			t.Fatalf("expected generated file %q, got error: %v", file, err)
		}
	}
}

func TestCreateBizGeneration(t *testing.T) {
	tmpDir := t.TempDir()
	cmd := NewCommand()
	cmd.SetArgs([]string{"biz", "orders", "--path", tmpDir, "--with-test", "--skip-post"})

	if err := captureOutput(t, cmd.Execute); err != nil {
		t.Fatalf("biz create command failed: %v", err)
	}

	base := filepath.Join(tmpDir, "biz", "orders")
	expectedFiles := []string{
		filepath.Join(base, "orders.go"),
		filepath.Join(base, "handler/provider.go"),
		filepath.Join(base, "router/provider.go"),
		filepath.Join(base, "service/provider.go"),
		filepath.Join(base, "tests/handler_test.go"),
	}

	for _, file := range expectedFiles {
		if _, err := os.Stat(file); err != nil {
			t.Fatalf("expected generated file %q, got error: %v", file, err)
		}
	}
}

func TestCreateCurrentDirectoryMarkerUsesDirectoryName(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatalf("create project directory: %v", err)
	}
	t.Chdir(project)

	cmd := NewCommand()
	cmd.SetArgs([]string{"core", ".", "--yes", "--skip-post"})
	if err := captureOutput(t, cmd.Execute); err != nil {
		t.Fatalf("current-directory extension generation failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "core", "project", "project.go")); err != nil {
		t.Fatalf("expected extension generated from directory name: %v", err)
	}
}

func TestCreateCurrentDirectoryConflictsAreRejected(t *testing.T) {
	project := filepath.Join(t.TempDir(), "project")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatalf("create project directory: %v", err)
	}
	t.Chdir(project)
	existingPath := filepath.Join("core", filepath.Base(project), filepath.Base(project)+".go")
	if err := os.MkdirAll(filepath.Dir(existingPath), 0755); err != nil {
		t.Fatalf("create extension directory: %v", err)
	}
	existing := []byte("preserve this extension")
	if err := os.WriteFile(existingPath, existing, 0644); err != nil {
		t.Fatalf("create existing extension: %v", err)
	}

	cmd := NewCommand()
	cmd.SetArgs([]string{"core", ".", "--yes", "--skip-post"})
	err := captureOutput(t, cmd.Execute)
	if err == nil {
		t.Fatal("expected extension generation to reject existing files")
	}
	basePath := filepath.Join(project, "core", filepath.Base(project))
	if !strings.Contains(err.Error(), basePath) {
		t.Fatalf("expected conflict to identify %s, got: %v", basePath, err)
	}
	content, readErr := os.ReadFile(existingPath)
	if readErr != nil {
		t.Fatalf("read existing extension: %v", readErr)
	}
	if string(content) != string(existing) {
		t.Fatalf("existing extension was modified: %q", content)
	}
}

func TestCreateDryRunJSONDoesNotWriteFiles(t *testing.T) {
	tmpDir := t.TempDir()
	cmd := NewCommand()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"core", "audit", "--path", tmpDir, "--dry-run", "--output", "json", "--use-gorm", "--db", "sqlite", "--with-cmd"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("dry-run create command failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "core", "audit")); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run not to create files, stat error: %v", err)
	}
	for _, expected := range []string{`"dry_run": true`, `"base_path"`, `"module_requirements"`} {
		if !bytes.Contains(output.Bytes(), []byte(expected)) {
			t.Fatalf("expected json output to contain %s, got %s", expected, output.String())
		}
	}
}
