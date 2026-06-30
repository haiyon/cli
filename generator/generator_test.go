package generator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateDryRunBuildsPlanWithoutWritingFiles(t *testing.T) {
	tmpDir := t.TempDir()
	opts := DefaultOptions()
	opts.Name = "sample"
	opts.Type = "direct"
	opts.Standalone = true
	opts.WithCmd = true
	opts.OutputPath = tmpDir
	opts.UseGorm = true
	opts.DBDriver = "sqlite"
	opts.DryRun = true

	result, err := Generate(opts)
	if err != nil {
		t.Fatalf("dry-run generation failed: %v", err)
	}
	if !result.DryRun || result.Applied {
		t.Fatalf("unexpected dry-run result: %#v", result)
	}
	if result.Plan.BasePath != filepath.Join(tmpDir, "sample") {
		t.Fatalf("unexpected base path: %q", result.Plan.BasePath)
	}
	if len(result.Plan.Files) == 0 || len(result.Plan.Directories) == 0 {
		t.Fatalf("expected dry-run plan to include files and directories: %#v", result.Plan)
	}
	if _, err := os.Stat(result.Plan.BasePath); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run not to create base path, stat error: %v", err)
	}
}

func TestGenerateDryRunReportsConflicts(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmpDir, "sample"), 0755); err != nil {
		t.Fatalf("failed to create conflict directory: %v", err)
	}

	opts := DefaultOptions()
	opts.Name = "sample"
	opts.Type = "direct"
	opts.Standalone = true
	opts.OutputPath = tmpDir
	opts.DryRun = true

	result, err := Generate(opts)
	if err != nil {
		t.Fatalf("dry-run conflict planning failed: %v", err)
	}
	if len(result.Plan.Conflicts) != 1 {
		t.Fatalf("expected one conflict, got %#v", result.Plan.Conflicts)
	}
}

func TestGenerateRejectsUnsupportedDatabaseDriver(t *testing.T) {
	opts := DefaultOptions()
	opts.Name = "graph"
	opts.Type = "direct"
	opts.Standalone = true
	opts.DBDriver = "neo4j"
	opts.DryRun = true

	if _, err := Generate(opts); err == nil {
		t.Fatal("expected unsupported database driver error")
	}
}

func TestGenerateRejectsMultipleStorageDrivers(t *testing.T) {
	opts := DefaultOptions()
	opts.Name = "storage"
	opts.Type = "direct"
	opts.Standalone = true
	opts.UseMinio = true
	opts.UseS3Storage = true
	opts.DryRun = true

	if _, err := Generate(opts); err == nil {
		t.Fatal("expected storage driver conflict error")
	}
}

func TestGenerateModularDryRunBuildsProductPlan(t *testing.T) {
	tmpDir := t.TempDir()
	opts := DefaultOptions()
	opts.Name = "product"
	opts.Type = "direct"
	opts.ProjectType = ProjectTypeModular
	opts.Standalone = true
	opts.WithCmd = true
	opts.OutputPath = tmpDir
	opts.DryRun = true

	result, err := Generate(opts)
	if err != nil {
		t.Fatalf("modular dry-run generation failed: %v", err)
	}
	if result.Plan.ProjectType != ProjectTypeModular {
		t.Fatalf("unexpected project type: %q", result.Plan.ProjectType)
	}
	if result.Plan.Database.Driver != "postgres" {
		t.Fatalf("expected modular init to default to postgres, got %q", result.Plan.Database.Driver)
	}
	for _, expected := range []string{"core/doc.go", "biz/doc.go", "plugin/doc.go", "internal/server/http.go"} {
		if !containsString(result.Plan.Files, expected) {
			t.Fatalf("expected modular plan file %q in %#v", expected, result.Plan.Files)
		}
	}
	for _, operation := range result.Plan.Operations {
		if operation.Name == "generate Ent client" {
			t.Fatalf("modular root plan must not run root Ent generation: %#v", result.Plan.Operations)
		}
	}
}

func TestGenerateServiceDryRunKeepsDependenciesScoped(t *testing.T) {
	tmpDir := t.TempDir()
	opts := DefaultOptions()
	opts.Name = "api"
	opts.Type = "direct"
	opts.Standalone = true
	opts.OutputPath = tmpDir
	opts.DryRun = true

	result, err := Generate(opts)
	if err != nil {
		t.Fatalf("service dry-run generation failed: %v", err)
	}

	for _, unexpected := range []string{
		"internal/server/exts.go",
		"features/storage.go",
	} {
		if containsString(result.Plan.Files, unexpected) {
			t.Fatalf("service plan must not include %q: %#v", unexpected, result.Plan.Files)
		}
	}

	for _, unexpected := range []string{
		"github.com/ncobase/ncore/extension",
		"github.com/ncobase/ncore/security",
		"github.com/ncobase/ncore/logging/tracing",
		"github.com/prometheus/client_golang",
	} {
		if hasModuleRequirement(result.Plan.ModuleRequirements, unexpected) {
			t.Fatalf("service plan must not require %q: %#v", unexpected, result.Plan.ModuleRequirements)
		}
	}
}

func TestGenerateTracingAndStorageAddExplicitModules(t *testing.T) {
	tmpDir := t.TempDir()
	opts := DefaultOptions()
	opts.Name = "files"
	opts.Type = "direct"
	opts.Standalone = true
	opts.OutputPath = tmpDir
	opts.WithTracing = true
	opts.UseS3Storage = true
	opts.DryRun = true

	result, err := Generate(opts)
	if err != nil {
		t.Fatalf("storage dry-run generation failed: %v", err)
	}

	if !containsString(result.Plan.Files, "features/storage.go") {
		t.Fatalf("storage plan must include features/storage.go: %#v", result.Plan.Files)
	}

	for _, expected := range []string{
		"github.com/ncobase/ncore/ctxutil/storage",
		"github.com/ncobase/ncore/logging/tracing",
		"github.com/ncobase/ncore/oss",
		"github.com/ncobase/ncore/oss/s3",
		"go.opentelemetry.io/otel",
	} {
		if !hasModuleRequirement(result.Plan.ModuleRequirements, expected) {
			t.Fatalf("expected module requirement %q in %#v", expected, result.Plan.ModuleRequirements)
		}
	}
}

func containsString(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func hasModuleRequirement(requirements []ModuleRequirement, expected string) bool {
	for _, requirement := range requirements {
		if requirement.Module == expected {
			return true
		}
	}
	return false
}
