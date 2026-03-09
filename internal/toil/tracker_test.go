package toil

import (
	"testing"
	"time"

	"github.com/devopssrepractice/sre-toolkit/internal/storage"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
)

func newTestTracker(t *testing.T, categories []string) *Tracker {
	t.Helper()
	store, err := storage.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	return NewTracker(store, categories)
}

// =============================================================================
// NewTracker
// =============================================================================

func TestNewTracker_DefaultCategories(t *testing.T) {
	tracker := newTestTracker(t, nil)
	cats := tracker.Categories()
	if len(cats) == 0 {
		t.Fatal("expected default categories")
	}
	expected := []string{"deployment", "monitoring", "capacity", "access-management", "incident-response", "config-changes", "on-call"}
	if len(cats) != len(expected) {
		t.Fatalf("expected %d default categories, got %d", len(expected), len(cats))
	}
	for i, c := range expected {
		if cats[i] != c {
			t.Errorf("category[%d]: got %q, want %q", i, cats[i], c)
		}
	}
}

func TestNewTracker_CustomCategories(t *testing.T) {
	tracker := newTestTracker(t, []string{"deploy", "alerts"})
	cats := tracker.Categories()
	if len(cats) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(cats))
	}
}

// =============================================================================
// Log
// =============================================================================

func TestLog(t *testing.T) {
	tracker := newTestTracker(t, nil)

	entry, err := tracker.Log(
		"deployment",
		"Manual rollback",
		30*time.Minute,
		models.AutomationFull,
		"weekly",
	)
	if err != nil {
		t.Fatalf("Log: %v", err)
	}

	if entry.ID == "" {
		t.Error("expected non-empty ID")
	}
	if entry.Category != "deployment" {
		t.Errorf("category: %q", entry.Category)
	}
	if entry.Description != "Manual rollback" {
		t.Errorf("description: %q", entry.Description)
	}
	if entry.Duration != 30*time.Minute {
		t.Errorf("duration: %v", entry.Duration)
	}
	if entry.AutomationPotential != models.AutomationFull {
		t.Errorf("automation: %q", entry.AutomationPotential)
	}
	if entry.Frequency != "weekly" {
		t.Errorf("frequency: %q", entry.Frequency)
	}
	if entry.LoggedAt.IsZero() {
		t.Error("logged_at should be set")
	}
}

func TestLog_InvalidCategory(t *testing.T) {
	tracker := newTestTracker(t, nil)

	_, err := tracker.Log("nonexistent", "desc", time.Minute, models.AutomationNone, "daily")
	if err == nil {
		t.Fatal("expected error for invalid category")
	}
}

func TestLog_CustomCategory(t *testing.T) {
	tracker := newTestTracker(t, []string{"custom-cat"})

	entry, err := tracker.Log("custom-cat", "task", time.Hour, models.AutomationPartial, "monthly")
	if err != nil {
		t.Fatalf("Log: %v", err)
	}
	if entry.Category != "custom-cat" {
		t.Errorf("category: %q", entry.Category)
	}

	// Ensure default categories are rejected
	_, err = tracker.Log("deployment", "task", time.Hour, models.AutomationNone, "daily")
	if err == nil {
		t.Error("expected error for category not in custom list")
	}
}

// =============================================================================
// List
// =============================================================================

func TestList_Empty(t *testing.T) {
	tracker := newTestTracker(t, nil)

	entries, err := tracker.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestList_MultipleEntries(t *testing.T) {
	tracker := newTestTracker(t, nil)

	tracker.Log("deployment", "rollback 1", 15*time.Minute, models.AutomationFull, "weekly")
	tracker.Log("monitoring", "alert tuning", 45*time.Minute, models.AutomationPartial, "monthly")
	tracker.Log("on-call", "pager duty rotation", 10*time.Minute, models.AutomationNone, "weekly")

	entries, err := tracker.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(entries) != 3 {
		t.Errorf("expected 3 entries, got %d", len(entries))
	}
}

// =============================================================================
// GenerateReport
// =============================================================================

func TestGenerateReport_Weekly(t *testing.T) {
	tracker := newTestTracker(t, nil)

	// Log entries (they all get LoggedAt = time.Now(), so within any recent window)
	tracker.Log("deployment", "rollback", 30*time.Minute, models.AutomationFull, "weekly")
	tracker.Log("deployment", "deploy fix", 15*time.Minute, models.AutomationPartial, "daily")
	tracker.Log("monitoring", "alert noise", 45*time.Minute, models.AutomationFull, "daily")

	report, err := tracker.GenerateReport("weekly")
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}

	if report.Period != "weekly" {
		t.Errorf("period: %q", report.Period)
	}
	if report.TotalEntries != 3 {
		t.Errorf("total entries: %d", report.TotalEntries)
	}
	if report.TotalDuration != 90*time.Minute {
		t.Errorf("total duration: %v, want %v", report.TotalDuration, 90*time.Minute)
	}
	if len(report.ByCategory) != 2 {
		t.Errorf("expected 2 categories, got %d", len(report.ByCategory))
	}

	deployStats := report.ByCategory["deployment"]
	if deployStats.Count != 2 {
		t.Errorf("deployment count: %d", deployStats.Count)
	}
	if deployStats.TotalDuration != 45*time.Minute {
		t.Errorf("deployment total: %v", deployStats.TotalDuration)
	}
	if deployStats.AvgDuration != 22*time.Minute+30*time.Second {
		t.Errorf("deployment avg: %v", deployStats.AvgDuration)
	}

	monStats := report.ByCategory["monitoring"]
	if monStats.Count != 1 {
		t.Errorf("monitoring count: %d", monStats.Count)
	}
}

func TestGenerateReport_Monthly(t *testing.T) {
	tracker := newTestTracker(t, nil)
	tracker.Log("on-call", "page", 10*time.Minute, models.AutomationNone, "ad-hoc")

	report, err := tracker.GenerateReport("monthly")
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}
	if report.Period != "monthly" {
		t.Errorf("period: %q", report.Period)
	}
}

func TestGenerateReport_DefaultPeriod(t *testing.T) {
	tracker := newTestTracker(t, nil)

	report, err := tracker.GenerateReport("invalid-period")
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}
	if report.Period != "monthly" {
		t.Errorf("expected default period 'monthly', got %q", report.Period)
	}
}

func TestGenerateReport_AutomatableFiltering(t *testing.T) {
	tracker := newTestTracker(t, nil)

	// 2 fully automatable, 1 partial, 1 none
	tracker.Log("deployment", "task1", 60*time.Minute, models.AutomationFull, "daily")
	tracker.Log("monitoring", "task2", 30*time.Minute, models.AutomationFull, "weekly")
	tracker.Log("capacity", "task3", 20*time.Minute, models.AutomationPartial, "monthly")
	tracker.Log("on-call", "task4", 10*time.Minute, models.AutomationNone, "ad-hoc")

	report, err := tracker.GenerateReport("weekly")
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}

	// TopAutomatable should include the 3 entries with Full or Partial potential
	if len(report.TopAutomatable) != 3 {
		t.Errorf("expected 3 automatable entries, got %d", len(report.TopAutomatable))
	}

	// Sorted by duration descending
	if len(report.TopAutomatable) >= 2 {
		if report.TopAutomatable[0].Duration < report.TopAutomatable[1].Duration {
			t.Error("top automatable should be sorted by duration descending")
		}
	}

	// Estimated savings should be > 0
	if report.EstimatedSavings <= 0 {
		t.Error("expected positive estimated savings")
	}
}

func TestGenerateReport_TopAutomatable_CappedAt5(t *testing.T) {
	tracker := newTestTracker(t, nil)
	categories := tracker.Categories()

	// Log 7 fully automatable entries
	for i := 0; i < 7 && i < len(categories); i++ {
		tracker.Log(categories[i], "task", time.Duration(i+1)*time.Minute, models.AutomationFull, "weekly")
	}

	report, err := tracker.GenerateReport("weekly")
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}

	if len(report.TopAutomatable) > 5 {
		t.Errorf("top automatable should be capped at 5, got %d", len(report.TopAutomatable))
	}
}

func TestGenerateReport_Empty(t *testing.T) {
	tracker := newTestTracker(t, nil)

	report, err := tracker.GenerateReport("weekly")
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}
	if report.TotalEntries != 0 {
		t.Errorf("expected 0 entries, got %d", report.TotalEntries)
	}
	if report.TotalDuration != 0 {
		t.Errorf("expected 0 duration, got %v", report.TotalDuration)
	}
}

// =============================================================================
// frequencyMultiplier
// =============================================================================

func TestFrequencyMultiplier(t *testing.T) {
	tests := []struct {
		freq string
		want float64
	}{
		{"daily", 365.0},
		{"weekly", 52.0},
		{"monthly", 12.0},
		{"ad-hoc", 4.0},
		{"unknown", 4.0},
		{"", 4.0},
	}

	for _, tt := range tests {
		t.Run(tt.freq, func(t *testing.T) {
			got := frequencyMultiplier(tt.freq)
			if got != tt.want {
				t.Errorf("frequencyMultiplier(%q) = %v, want %v", tt.freq, got, tt.want)
			}
		})
	}
}
