package toil

import (
	"testing"

	"github.com/spf13/viper"
)

// =============================================================================
// Cmd (parent command structure)
// =============================================================================

func TestCmd_SubCommands(t *testing.T) {
	names := map[string]bool{}
	for _, c := range Cmd.Commands() {
		names[c.Name()] = true
	}
	for _, name := range []string{"log", "report", "analyze", "categories"} {
		if !names[name] {
			t.Errorf("missing subcommand %q", name)
		}
	}
}

// =============================================================================
// toil categories
// =============================================================================

func TestCategoriesCmd(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)
	viper.Set("toil.categories", []string{})

	err := runCategories(categoriesCmd, nil)
	if err != nil {
		t.Fatalf("runCategories: %v", err)
	}
}

// =============================================================================
// toil log
// =============================================================================

func TestLogCmd(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)
	viper.Set("toil.categories", []string{})

	logCategory = "deployment"
	logDescription = "Manual deploy"
	logDuration = "30m"
	logAutomation = "full"
	logFrequency = "weekly"

	err := runLog(logCmd, nil)
	if err != nil {
		t.Fatalf("runLog: %v", err)
	}
}

func TestLogCmd_InvalidCategory(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)
	viper.Set("toil.categories", []string{})

	logCategory = "not-a-real-category"
	logDescription = "Nope"
	logDuration = "10m"
	logAutomation = "none"
	logFrequency = "daily"

	err := runLog(logCmd, nil)
	if err == nil {
		t.Fatal("expected error for invalid category")
	}
}

func TestLogCmd_InvalidDuration(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)
	viper.Set("toil.categories", []string{})

	logCategory = "deployment"
	logDescription = "Test"
	logDuration = "not-a-duration"
	logAutomation = "none"
	logFrequency = "daily"

	err := runLog(logCmd, nil)
	if err == nil {
		t.Fatal("expected error for invalid duration")
	}
}

// =============================================================================
// toil report
// =============================================================================

func TestReportCmd(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)
	viper.Set("toil.categories", []string{})

	reportPeriod = "weekly"

	err := runReport(reportCmd, nil)
	if err != nil {
		t.Fatalf("runReport: %v", err)
	}
}

func TestReportCmd_WithEntries(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)
	viper.Set("toil.categories", []string{})

	// Log some entries first
	logCategory = "deployment"
	logDescription = "Deploy"
	logDuration = "30m"
	logAutomation = "full"
	logFrequency = "weekly"
	runLog(logCmd, nil)

	logCategory = "monitoring"
	logDescription = "Alert tuning"
	logDuration = "45m"
	logAutomation = "partial"
	logFrequency = "monthly"
	runLog(logCmd, nil)

	reportPeriod = "monthly"

	err := runReport(reportCmd, nil)
	if err != nil {
		t.Fatalf("runReport: %v", err)
	}
}

// =============================================================================
// toil analyze
// =============================================================================

func TestAnalyzeCmd(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)
	viper.Set("toil.categories", []string{})

	err := runAnalyze(analyzeCmd, nil)
	if err != nil {
		t.Fatalf("runAnalyze: %v", err)
	}
}
