package slo

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/devopssrepractice/sre-toolkit/pkg/models"
)

// =============================================================================
// Calculator Tests
// =============================================================================

func TestCalculateErrorBudget(t *testing.T) {
	calc := NewCalculator()

	tests := []struct {
		name          string
		target        float64
		windowDays    int
		wantMinutes   float64
		wantBudgetPct float64
	}{
		{"99.9% over 30d", 99.9, 30, 43.2, 0.1},
		{"99.99% over 30d", 99.99, 30, 4.32, 0.01},
		{"99.0% over 30d", 99.0, 30, 432.0, 1.0},
		{"99.9% over 7d", 99.9, 7, 10.08, 0.1},
		{"99.9% over 1d", 99.9, 1, 1.44, 0.1},
		{"99.5% over 90d", 99.5, 90, 648.0, 0.5},
		{"100% over 30d (zero budget)", 100.0, 30, 0.0, 0.0},
		{"95% over 30d (large budget)", 95.0, 30, 2160.0, 5.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMin, gotPct := calc.CalculateErrorBudget(tt.target, tt.windowDays)

			if math.Abs(gotMin-tt.wantMinutes) > 0.01 {
				t.Errorf("minutes = %.4f, want %.4f", gotMin, tt.wantMinutes)
			}
			if math.Abs(gotPct-tt.wantBudgetPct) > 0.001 {
				t.Errorf("budgetPct = %.4f, want %.4f", gotPct, tt.wantBudgetPct)
			}
		})
	}
}

func TestCalculateBurnRate(t *testing.T) {
	calc := NewCalculator()

	tests := []struct {
		name      string
		errorRate float64
		target    float64
		want      float64
	}{
		{"exact budget consumption", 0.001, 0.999, 1.0},
		{"2x burn", 0.002, 0.999, 2.0},
		{"14.4x critical", 0.0144, 0.999, 14.4},
		{"half budget", 0.0005, 0.999, 0.5},
		{"zero errors", 0.0, 0.999, 0.0},
		{"100% target (inf)", 0.001, 1.0, math.Inf(1)},
		{"99% target, 1% error", 0.01, 0.99, 1.0},
		{"99% target, 10% error", 0.10, 0.99, 10.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calc.CalculateBurnRate(tt.errorRate, tt.target)
			if math.IsInf(tt.want, 1) {
				if !math.IsInf(got, 1) {
					t.Errorf("got %v, want +Inf", got)
				}
				return
			}
			if math.Abs(got-tt.want) > 0.01 {
				t.Errorf("got %.4f, want %.4f", got, tt.want)
			}
		})
	}
}

func TestCalculateSLOStatus(t *testing.T) {
	calc := NewCalculator()

	slo := models.SLODefinition{
		Name:    "api-availability",
		Service: "api-gateway",
		Target:  99.9,
		Window:  "30d",
	}

	t.Run("healthy — above target", func(t *testing.T) {
		status := calc.CalculateSLOStatus(slo, 99.95)

		if !status.IsHealthy {
			t.Error("expected healthy")
		}
		if status.BudgetConsumed > 50 {
			t.Errorf("expected low consumption, got %.2f%%", status.BudgetConsumed)
		}
		if status.BurnRate >= 1.0 {
			t.Errorf("expected burn < 1.0, got %.2f", status.BurnRate)
		}
		if status.BudgetRemaining <= 0 {
			t.Errorf("expected positive remaining, got %.2f", status.BudgetRemaining)
		}
	})

	t.Run("unhealthy — below target", func(t *testing.T) {
		status := calc.CalculateSLOStatus(slo, 99.7)

		if status.IsHealthy {
			t.Error("expected unhealthy")
		}
		if status.BudgetConsumed <= 100 {
			t.Errorf("expected consumed > 100%%, got %.2f%%", status.BudgetConsumed)
		}
		if status.BudgetRemaining != 0 {
			t.Errorf("expected 0 remaining, got %.2f", status.BudgetRemaining)
		}
	})

	t.Run("exactly at target", func(t *testing.T) {
		status := calc.CalculateSLOStatus(slo, 99.9)

		if !status.IsHealthy {
			t.Error("expected healthy at exact target")
		}
		if status.BurnRate != 1.0 {
			t.Errorf("expected burn rate 1.0, got %.2f", status.BurnRate)
		}
		// At exact target: consumed = target - currentSLI = 0, so budget consumed = 0%
		if status.BudgetConsumed != 0.0 {
			t.Errorf("expected 0%% consumed at exact target, got %.2f%%", status.BudgetConsumed)
		}
	})

	t.Run("well above target — zero consumed", func(t *testing.T) {
		status := calc.CalculateSLOStatus(slo, 100.0)

		if !status.IsHealthy {
			t.Error("expected healthy")
		}
		if status.BudgetConsumed != 0 {
			t.Errorf("expected 0 consumed, got %.2f", status.BudgetConsumed)
		}
		if status.BudgetRemaining != 100.0 {
			t.Errorf("expected 100 remaining, got %.2f", status.BudgetRemaining)
		}
	})

	t.Run("fields populated correctly", func(t *testing.T) {
		status := calc.CalculateSLOStatus(slo, 99.95)

		if status.Definition.Name != "api-availability" {
			t.Errorf("definition name: %q", status.Definition.Name)
		}
		if status.CurrentValue != 99.95 {
			t.Errorf("current value: %.2f", status.CurrentValue)
		}
		if status.TargetValue != 99.9 {
			t.Errorf("target value: %.2f", status.TargetValue)
		}
		if math.Abs(status.BudgetTotal-0.1) > 0.001 {
			t.Errorf("budget total: %.4f, want ~0.1", status.BudgetTotal)
		}
		if status.EvaluatedAt.IsZero() {
			t.Error("evaluated_at should be set")
		}
	})
}

func TestCalculateMultiWindowBurnRate(t *testing.T) {
	calc := NewCalculator()

	slo := models.SLODefinition{
		Name:    "api-availability",
		Service: "api-gateway",
		Target:  99.9,
		Window:  "30d",
	}

	t.Run("critical alert fires on high error rates", func(t *testing.T) {
		errorRates := map[string]float64{
			"1h":  0.02,
			"6h":  0.015,
			"1d":  0.005,
			"3d":  0.002,
			"30d": 0.001,
		}

		result := calc.CalculateMultiWindowBurnRate(slo, errorRates)

		if !result.AlertFiring {
			t.Error("expected alert firing")
		}
		if len(result.Windows) != 5 {
			t.Fatalf("expected 5 windows, got %d", len(result.Windows))
		}
		if result.Windows[0].Severity != "critical" {
			t.Errorf("1h should be critical, got %q", result.Windows[0].Severity)
		}
		if result.Service != "api-gateway" {
			t.Errorf("service: %q", result.Service)
		}
		if result.SLOName != "api-availability" {
			t.Errorf("slo name: %q", result.SLOName)
		}
	})

	t.Run("no alert when all healthy", func(t *testing.T) {
		errorRates := map[string]float64{
			"1h":  0.0001,
			"6h":  0.0001,
			"1d":  0.0001,
			"3d":  0.0001,
			"30d": 0.0001,
		}

		result := calc.CalculateMultiWindowBurnRate(slo, errorRates)

		if result.AlertFiring {
			t.Error("expected no alert")
		}
		for _, w := range result.Windows {
			if w.Severity != "ok" {
				t.Errorf("window %q: expected ok, got %q", w.Window, w.Severity)
			}
		}
	})

	t.Run("warning severity for mid-range burn rate", func(t *testing.T) {
		// 6h window: warning >= 3.0, critical >= 6.0
		// error rate 0.004 / budget 0.001 = 4.0 → warning
		errorRates := map[string]float64{
			"6h": 0.004,
		}

		result := calc.CalculateMultiWindowBurnRate(slo, errorRates)

		if !result.AlertFiring {
			t.Error("expected alert firing for warning")
		}
		if len(result.Windows) != 1 {
			t.Fatalf("expected 1 window, got %d", len(result.Windows))
		}
		if result.Windows[0].Severity != "warning" {
			t.Errorf("expected warning, got %q", result.Windows[0].Severity)
		}
	})

	t.Run("partial windows — only supplied keys", func(t *testing.T) {
		errorRates := map[string]float64{
			"1h": 0.0001,
		}
		result := calc.CalculateMultiWindowBurnRate(slo, errorRates)
		if len(result.Windows) != 1 {
			t.Errorf("expected 1 window result, got %d", len(result.Windows))
		}
	})

	t.Run("evaluated_at is set", func(t *testing.T) {
		result := calc.CalculateMultiWindowBurnRate(slo, map[string]float64{"1h": 0.001})
		if result.EvaluatedAt.IsZero() {
			t.Error("evaluated_at should not be zero")
		}
	})
}

func TestParseWindow(t *testing.T) {
	tests := []struct {
		input   string
		want    int
		wantErr bool
	}{
		{"30d", 30, false},
		{"7d", 7, false},
		{"1d", 1, false},
		{"1w", 7, false},
		{"4w", 28, false},
		{"24h", 1, false},
		{"48h", 2, false},
		{"12h", 1, false}, // rounds to 1 day minimum
		{"", 0, true},
		{"d", 0, true},
		{"abc", 0, true},
		{"10x", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseWindow(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// =============================================================================
// Models / Definitions Tests
// =============================================================================

func TestValidateDefinition(t *testing.T) {
	t.Run("valid definition", func(t *testing.T) {
		slo := models.SLODefinition{
			Name:    "api-availability",
			Service: "api-gateway",
			SLI: models.SLI{
				Type:       models.SLIAvailability,
				GoodQuery:  "sum(rate(http_requests_total{status!~'5..'}[5m]))",
				TotalQuery: "sum(rate(http_requests_total[5m]))",
			},
			Target: 99.9,
			Window: "30d",
		}
		errs := ValidateDefinition(slo)
		if len(errs) != 0 {
			t.Errorf("expected 0 errors, got %v", errs)
		}
	})

	t.Run("completely empty definition", func(t *testing.T) {
		slo := models.SLODefinition{}
		errs := ValidateDefinition(slo)
		// Should catch: name, service, target, window, sli.type, sli.good_query, sli.total_query
		if len(errs) < 5 {
			t.Errorf("expected >= 5 errors, got %d: %v", len(errs), errs)
		}
	})

	t.Run("invalid target > 100", func(t *testing.T) {
		slo := models.SLODefinition{
			Name: "x", Service: "x", Target: 100.1, Window: "30d",
			SLI: models.SLI{Type: "availability", GoodQuery: "q", TotalQuery: "q"},
		}
		errs := ValidateDefinition(slo)
		found := false
		for _, e := range errs {
			if e == "target must be between 0 and 100, got 100.10" {
				found = true
			}
		}
		if !found {
			t.Errorf("expected target error, got: %v", errs)
		}
	})

	t.Run("invalid target <= 0", func(t *testing.T) {
		slo := models.SLODefinition{
			Name: "x", Service: "x", Target: 0, Window: "30d",
			SLI: models.SLI{Type: "availability", GoodQuery: "q", TotalQuery: "q"},
		}
		errs := ValidateDefinition(slo)
		if len(errs) == 0 {
			t.Error("expected error for target <= 0")
		}
	})

	t.Run("invalid window format", func(t *testing.T) {
		slo := models.SLODefinition{
			Name: "x", Service: "x", Target: 99.9, Window: "invalid",
			SLI: models.SLI{Type: "availability", GoodQuery: "q", TotalQuery: "q"},
		}
		errs := ValidateDefinition(slo)
		if len(errs) != 1 {
			t.Errorf("expected 1 error, got %d: %v", len(errs), errs)
		}
	})

	t.Run("missing SLI fields", func(t *testing.T) {
		slo := models.SLODefinition{
			Name: "x", Service: "x", Target: 99.9, Window: "30d",
			SLI: models.SLI{},
		}
		errs := ValidateDefinition(slo)
		if len(errs) != 3 {
			t.Errorf("expected 3 SLI errors, got %d: %v", len(errs), errs)
		}
	})
}

func TestLoadDefinitions(t *testing.T) {
	dir := t.TempDir()

	// Write a valid YAML file
	content := `slos:
  - name: test-slo
    service: test-service
    sli:
      type: availability
      good_query: "good"
      total_query: "total"
    target: 99.9
    window: 30d
  - name: test-slo-2
    service: test-service
    sli:
      type: latency
      good_query: "good2"
      total_query: "total2"
      threshold: 0.5
    target: 99.0
    window: 7d
`
	os.WriteFile(filepath.Join(dir, "slos.yaml"), []byte(content), 0644)

	// Write a non-YAML file (should be skipped)
	os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not yaml"), 0644)

	defs, err := LoadDefinitions(dir)
	if err != nil {
		t.Fatalf("LoadDefinitions: %v", err)
	}
	if len(defs) != 2 {
		t.Fatalf("expected 2 definitions, got %d", len(defs))
	}

	if defs[0].Name != "test-slo" {
		t.Errorf("first SLO name: %q", defs[0].Name)
	}
	if defs[1].Target != 99.0 {
		t.Errorf("second SLO target: %.1f", defs[1].Target)
	}
}

func TestLoadDefinitions_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	defs, err := LoadDefinitions(dir)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(defs) != 0 {
		t.Errorf("expected 0, got %d", len(defs))
	}
}

func TestLoadDefinitions_NonexistentDir(t *testing.T) {
	_, err := LoadDefinitions("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Fatal("expected error for nonexistent dir")
	}
}

func TestLoadDefinitions_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte("{{{{not yaml"), 0644)

	_, err := LoadDefinitions(dir)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadDefinitions_MultipleFiles(t *testing.T) {
	dir := t.TempDir()

	f1 := `slos:
  - name: slo-a
    service: svc-a
    sli: {type: availability, good_query: g, total_query: t}
    target: 99.9
    window: 30d
`
	f2 := `slos:
  - name: slo-b
    service: svc-b
    sli: {type: latency, good_query: g, total_query: t}
    target: 99.0
    window: 7d
`
	os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(f1), 0644)
	os.WriteFile(filepath.Join(dir, "b.yml"), []byte(f2), 0644)

	defs, err := LoadDefinitions(dir)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(defs) != 2 {
		t.Fatalf("expected 2, got %d", len(defs))
	}
}
