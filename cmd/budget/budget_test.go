package budget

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
	for _, name := range []string{"status", "report", "alert"} {
		if !names[name] {
			t.Errorf("missing subcommand %q", name)
		}
	}
}

// =============================================================================
// budget status
// =============================================================================

func TestStatusCmd(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	statusService = ""

	err := runStatus(statusCmd, nil)
	if err != nil {
		t.Fatalf("runStatus: %v", err)
	}
}

func TestStatusCmd_EmptyDir(t *testing.T) {
	viper.Reset()
	viper.Set("slo.definitions_dir", t.TempDir())

	err := runStatus(statusCmd, nil)
	if err != nil {
		t.Fatalf("runStatus: %v", err)
	}
}

func TestStatusCmd_ServiceFilter(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	statusService = "nonexistent"

	err := runStatus(statusCmd, nil)
	if err != nil {
		t.Fatalf("runStatus: %v", err)
	}
}

// =============================================================================
// budget report
// =============================================================================

func TestReportCmd(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	reportFormat = "md"

	err := runReport(reportCmd, nil)
	if err != nil {
		t.Fatalf("runReport: %v", err)
	}
}

func TestReportCmd_JSON(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	reportFormat = "json"

	err := runReport(reportCmd, nil)
	if err != nil {
		t.Fatalf("runReport json: %v", err)
	}
}

func TestReportCmd_EmptyDir(t *testing.T) {
	viper.Reset()
	viper.Set("slo.definitions_dir", t.TempDir())

	err := runReport(reportCmd, nil)
	if err != nil {
		t.Fatalf("runReport: %v", err)
	}
}

// =============================================================================
// budget alert
// =============================================================================

func TestAlertCmd_NoDefinitions(t *testing.T) {
	viper.Reset()
	viper.Set("slo.definitions_dir", t.TempDir())

	alertThreshold = 80

	err := runAlert(alertCmd, nil)
	if err != nil {
		t.Fatalf("runAlert: %v", err)
	}
}

func TestAlertCmd_WithDefinitions(t *testing.T) {
	dir := t.TempDir()
	writeSLODef(t, dir)

	viper.Reset()
	viper.Set("slo.definitions_dir", dir)

	alertThreshold = 80

	// The alert uses a demo SLI of 99.95, which for 99.9 SLO consumes ~50% budget
	// Threshold of 80 should NOT fire
	err := runAlert(alertCmd, nil)
	if err != nil {
		t.Fatalf("runAlert: %v", err)
	}
}
