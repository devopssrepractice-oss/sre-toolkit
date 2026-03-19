package budget

import (
	"math"
	"testing"

	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
)

func TestGenerateReport(t *testing.T) {
	reporter := NewReporter()

	sloDef := models.SLODefinition{
		Name:    "api-availability",
		Service: "api-gateway",
		Target:  99.9,
		Window:  "30d",
	}

	t.Run("Healthy budget", func(t *testing.T) {
		report, err := reporter.GenerateReport(sloDef, 99.95)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if report.RemainingPct <= 0 {
			t.Error("Expected positive remaining budget")
		}
		if report.Trend != "improving" && report.Trend != "stable" {
			t.Errorf("Expected stable/improving trend, got %s", report.Trend)
		}
		// 99.9% SLO over 30 days = 43.2 minutes total budget
		if math.Abs(report.BudgetTotal-43.2) > 0.1 {
			t.Errorf("Expected ~43.2 min total budget, got %.2f", report.BudgetTotal)
		}
	})

	t.Run("Exhausted budget", func(t *testing.T) {
		report, err := reporter.GenerateReport(sloDef, 99.7)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if report.RemainingPct > 0 {
			t.Errorf("Expected exhausted budget, got %.2f%% remaining", report.RemainingPct)
		}
		if report.Trend != "degrading" {
			t.Errorf("Expected degrading trend, got %s", report.Trend)
		}
	})

	t.Run("Exactly at target", func(t *testing.T) {
		report, err := reporter.GenerateReport(sloDef, 99.9)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// At exact target: consumed = target - currentSLI = 0, so consumed% = 0
		if report.ConsumedPct != 0 {
			t.Errorf("at exact target consumed should be 0%%, got %.2f%%", report.ConsumedPct)
		}
	})

	t.Run("Report fields populated", func(t *testing.T) {
		report, err := reporter.GenerateReport(sloDef, 99.95)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if report.Service != "api-gateway" {
			t.Errorf("Service: %q", report.Service)
		}
		if report.SLOName != "api-availability" {
			t.Errorf("SLOName: %q", report.SLOName)
		}
		if report.Target != 99.9 {
			t.Errorf("Target: %v", report.Target)
		}
		if report.Window != "30d" {
			t.Errorf("Window: %q", report.Window)
		}
		if report.GeneratedAt.IsZero() {
			t.Error("GeneratedAt should be set")
		}
		if report.BudgetTotal <= 0 {
			t.Error("BudgetTotal should be positive")
		}
		if report.BudgetRemaining < 0 {
			t.Error("BudgetRemaining should be >= 0")
		}
	})

	t.Run("Invalid window", func(t *testing.T) {
		badDef := models.SLODefinition{
			Name:    "test",
			Service: "svc",
			Target:  99.9,
			Window:  "invalid",
		}
		_, err := reporter.GenerateReport(badDef, 99.95)
		if err == nil {
			t.Fatal("expected error for invalid window")
		}
	})

	t.Run("7d window budget", func(t *testing.T) {
		def7d := models.SLODefinition{
			Name:    "weekly-slo",
			Service: "api",
			Target:  99.9,
			Window:  "7d",
		}
		report, err := reporter.GenerateReport(def7d, 99.95)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// 7 days * 24 * 60 = 10080 min; 0.1% = 10.08 min
		if math.Abs(report.BudgetTotal-10.08) > 0.1 {
			t.Errorf("7d budget: %.2f, want ~10.08", report.BudgetTotal)
		}
	})

	t.Run("Trend stable range", func(t *testing.T) {
		// A burn rate between 0.5 and 1.5 should be "stable"
		// current = 99.925 → errors used = 0.075% of 0.1% budget = 75%, burn rate ~0.75
		report, err := reporter.GenerateReport(sloDef, 99.925)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if report.Trend != "stable" {
			t.Errorf("expected stable trend, got %q (burn rate leads to this)", report.Trend)
		}
	})
}

func TestCheckThreshold(t *testing.T) {
	reporter := NewReporter()

	tests := []struct {
		name      string
		consumed  float64
		threshold float64
		want      bool
	}{
		{"above threshold", 85.0, 80.0, true},
		{"below threshold", 85.0, 90.0, false},
		{"exactly at threshold", 80.0, 80.0, true},
		{"zero consumed", 0.0, 50.0, false},
		{"100 consumed", 100.0, 99.0, true},
		{"zero threshold", 10.0, 0.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := &models.BudgetReport{ConsumedPct: tt.consumed}
			got := reporter.CheckThreshold(report, tt.threshold)
			if got != tt.want {
				t.Errorf("CheckThreshold(consumed=%.1f, threshold=%.1f) = %v, want %v",
					tt.consumed, tt.threshold, got, tt.want)
			}
		})
	}
}
