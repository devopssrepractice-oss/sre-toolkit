package runbook

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func writeRunbook(t *testing.T, dir string) {
	t.Helper()
	content := `name: restart-service
description: Restart a service with health check
params:
  - name: service
    default: api-gateway
  - name: namespace
    default: production
steps:
  - name: Check current state
    type: manual
    message: "Verify service {{ .service }} is unhealthy before proceeding"
  - name: Restart service
    type: shell
    command: "echo Restarting {{ .service }}"
    timeout: "60s"
  - name: Verify health
    type: manual
    message: "Confirm service {{ .service }} is healthy"
`
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "restart-service.yaml"), []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
}

// =============================================================================
// Cmd (parent command structure)
// =============================================================================

func TestCmd_SubCommands(t *testing.T) {
	names := map[string]bool{}
	for _, c := range Cmd.Commands() {
		names[c.Name()] = true
	}
	for _, name := range []string{"run", "list", "validate"} {
		if !names[name] {
			t.Errorf("missing subcommand %q", name)
		}
	}
}

// =============================================================================
// runbook list
// =============================================================================

func TestListCmd(t *testing.T) {
	dir := t.TempDir()
	writeRunbook(t, dir)

	viper.Reset()
	viper.Set("runbook.definitions_dir", dir)

	err := runList(listCmd, nil)
	if err != nil {
		t.Fatalf("runList: %v", err)
	}
}

func TestListCmd_EmptyDir(t *testing.T) {
	viper.Reset()
	viper.Set("runbook.definitions_dir", t.TempDir())

	err := runList(listCmd, nil)
	if err != nil {
		t.Fatalf("runList: %v", err)
	}
}

// =============================================================================
// runbook validate
// =============================================================================

func TestValidateCmd_Valid(t *testing.T) {
	dir := t.TempDir()
	writeRunbook(t, dir)

	viper.Reset()
	viper.Set("runbook.definitions_dir", dir)

	err := runValidate(validateCmd, nil)
	if err != nil {
		t.Fatalf("runValidate: %v", err)
	}
}

func TestValidateCmd_Empty(t *testing.T) {
	viper.Reset()
	viper.Set("runbook.definitions_dir", t.TempDir())

	err := runValidate(validateCmd, nil)
	if err != nil {
		t.Fatalf("runValidate: %v", err)
	}
}

// =============================================================================
// runbook run (dry-run mode)
// =============================================================================

func TestRunCmd_DryRun(t *testing.T) {
	dir := t.TempDir()
	writeRunbook(t, dir)

	viper.Reset()
	viper.Set("runbook.definitions_dir", dir)

	runDryRun = true
	runAllowShell = false
	runParams = nil

	err := runRunbook(runCmd, []string{"restart-service"})
	if err != nil {
		t.Fatalf("runRunbook dry-run: %v", err)
	}
}

func TestRunCmd_NotFound(t *testing.T) {
	viper.Reset()
	viper.Set("runbook.definitions_dir", t.TempDir())

	runDryRun = true
	runAllowShell = false
	runParams = nil

	err := runRunbook(runCmd, []string{"nonexistent"})
	if err == nil {
		t.Fatal("expected error for nonexistent runbook")
	}
}

func TestRunCmd_WithParams(t *testing.T) {
	dir := t.TempDir()
	writeRunbook(t, dir)

	viper.Reset()
	viper.Set("runbook.definitions_dir", dir)

	runDryRun = true
	runAllowShell = false
	runParams = []string{"service=my-api", "namespace=staging"}

	err := runRunbook(runCmd, []string{"restart-service"})
	if err != nil {
		t.Fatalf("runRunbook with params: %v", err)
	}
}
