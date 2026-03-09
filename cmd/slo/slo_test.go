package slo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func writeSLODef(t *testing.T, dir string) {
	t.Helper()
	content := `slos:
  - name: api-availability
    service: api-gateway
    sli:
      type: availability
      good_query: "sum(rate(http_requests_total{status!~'5..'}[5m]))"
      total_query: "sum(rate(http_requests_total[5m]))"
    target: 99.9
    window: 30d
`
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "api.yaml"), []byte(content), 0o640); err != nil {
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
	expected := []string{"calculate", "burn-rate", "list", "validate", "generate-rules"}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("missing subcommand %q", name)
		}
	}
}

// =============================================================================
// slo calculate
// =============================================================================

func TestCalculateCmd_Offline(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	// Reset package-level flag variables
	calcService = ""
	calcSLI = 99.95
	calcOffline = true

	err := runCalculate(calculateCmd, nil)
	if err != nil {
		t.Fatalf("runCalculate: %v", err)
	}
}

func TestCalculateCmd_ServiceFilter(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	calcService = "nonexistent-service"
	calcSLI = 99.95
	calcOffline = true

	// Should succeed but print "No SLOs found" (output to stdout)
	err := runCalculate(calculateCmd, nil)
	if err != nil {
		t.Fatalf("runCalculate: %v", err)
	}
}

func TestCalculateCmd_EmptyDir(t *testing.T) {
	dir := t.TempDir()

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	calcService = ""
	calcSLI = 0
	calcOffline = false

	err := runCalculate(calculateCmd, nil)
	if err != nil {
		t.Fatalf("runCalculate: %v", err)
	}
}

// =============================================================================
// slo list
// =============================================================================

func TestListCmd(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	err := runList(listCmd, nil)
	if err != nil {
		t.Fatalf("runList: %v", err)
	}
}

func TestListCmd_EmptyDir(t *testing.T) {
	viper.Reset()
	viper.Set("slo.definitions_dir", t.TempDir())

	err := runList(listCmd, nil)
	if err != nil {
		t.Fatalf("runList: %v", err)
	}
}

// =============================================================================
// slo validate
// =============================================================================

func TestValidateCmd_Valid(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	err := runValidate(validateCmd, nil)
	if err != nil {
		t.Fatalf("runValidate: %v", err)
	}
}

func TestValidateCmd_Invalid(t *testing.T) {
	dir := t.TempDir()
	bad := `slos:
  - name: bad-slo
    service: test-svc
    target: 200
    window: 30d
`
	os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte(bad), 0o640)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	err := runValidate(validateCmd, nil)
	if err == nil {
		t.Fatal("expected validation failure")
	}
}

func TestValidateCmd_EmptyDir(t *testing.T) {
	viper.Reset()
	viper.Set("slo.definitions_dir", t.TempDir())

	err := runValidate(validateCmd, nil)
	if err != nil {
		t.Fatalf("runValidate: %v", err)
	}
}
