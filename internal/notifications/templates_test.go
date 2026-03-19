package notifications

import (
	"strings"
	"testing"
	"time"

	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
)

func testIncident() *models.Incident {
	now := time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC)
	resolved := now.Add(45 * time.Minute)
	return &models.Incident{
		ID:          "inc-test-123",
		Title:       "API Latency Spike",
		Description: "P99 latency exceeded 2s",
		Severity:    models.SeverityP1,
		Status:      models.StatusOpen,
		Commander:   "oncall@team.com",
		CreatedAt:   now,
		ResolvedAt:  &resolved,
		Timeline: []models.TimelineEvent{
			{Timestamp: now, Type: "status_change", Description: "Incident created"},
			{Timestamp: now.Add(10 * time.Minute), Type: "note", Description: "Investigating"},
		},
	}
}

func TestRenderIncident_Created(t *testing.T) {
	tmpl := RenderIncident(EventIncidentCreated, testIncident())

	if !strings.Contains(tmpl.Title, "P1") {
		t.Errorf("title should contain severity, got: %s", tmpl.Title)
	}
	if !strings.Contains(tmpl.Title, "API Latency Spike") {
		t.Errorf("title should contain incident title, got: %s", tmpl.Title)
	}
	if !strings.Contains(tmpl.Body, "oncall@team.com") {
		t.Errorf("body should contain commander, got: %s", tmpl.Body)
	}
	if tmpl.Color != "#ff0000" {
		t.Errorf("P1 color should be #ff0000, got: %s", tmpl.Color)
	}
}

func TestRenderIncident_Updated(t *testing.T) {
	inc := testIncident()
	inc.Status = models.StatusInvestigating
	tmpl := RenderIncident(EventIncidentUpdated, inc)

	if !strings.Contains(tmpl.Title, "Updated") {
		t.Errorf("title should mention 'Updated', got: %s", tmpl.Title)
	}
	if !strings.Contains(tmpl.Body, "investigating") {
		t.Errorf("body should contain status, got: %s", tmpl.Body)
	}
}

func TestRenderIncident_Resolved(t *testing.T) {
	inc := testIncident()
	inc.Status = models.StatusResolved
	tmpl := RenderIncident(EventIncidentResolved, inc)

	if !strings.Contains(tmpl.Title, "Resolved") {
		t.Errorf("title should mention 'Resolved', got: %s", tmpl.Title)
	}
	if !strings.Contains(tmpl.Body, "Duration") {
		t.Errorf("body should contain duration, got: %s", tmpl.Body)
	}
	if tmpl.Color != "#36a64f" {
		t.Errorf("resolved color should be #36a64f, got: %s", tmpl.Color)
	}
	// Check timeline entries count
	if !strings.Contains(tmpl.Body, "2") {
		t.Errorf("body should mention timeline entry count, got: %s", tmpl.Body)
	}
}

func TestRenderIncident_UnknownEvent(t *testing.T) {
	tmpl := RenderIncident(EventType("unknown"), testIncident())

	if !strings.Contains(tmpl.Title, "API Latency Spike") {
		t.Errorf("fallback title should contain incident title, got: %s", tmpl.Title)
	}
}

func TestRenderBudgetAlert_Warning(t *testing.T) {
	report := &models.BudgetReport{
		Service:      "api-gateway",
		SLOName:      "availability",
		RemainingPct: 25.0,
		ConsumedPct:  75.0,
		Trend:        "increasing",
		Window:       "30d",
	}

	tmpl := RenderBudgetAlert(report)

	if !strings.Contains(tmpl.Title, "⚠️") {
		t.Errorf("warning should use ⚠️ for >10%% remaining, got: %s", tmpl.Title)
	}
	if tmpl.Color != "#ff9900" {
		t.Errorf("warning color should be #ff9900, got: %s", tmpl.Color)
	}
	if !strings.Contains(tmpl.Body, "25.0%") {
		t.Errorf("body should contain remaining percentage, got: %s", tmpl.Body)
	}
}

func TestRenderBudgetAlert_Critical(t *testing.T) {
	report := &models.BudgetReport{
		Service:      "payments",
		SLOName:      "latency",
		RemainingPct: 5.0,
		ConsumedPct:  95.0,
		Trend:        "increasing",
		Window:       "7d",
	}

	tmpl := RenderBudgetAlert(report)

	if !strings.Contains(tmpl.Title, "🔴") {
		t.Errorf("critical should use 🔴 for <10%% remaining, got: %s", tmpl.Title)
	}
	if tmpl.Color != "#ff0000" {
		t.Errorf("critical color should be #ff0000, got: %s", tmpl.Color)
	}
}

func TestFormatMarkdown(t *testing.T) {
	tmpl := Template{
		Title: "Test Title",
		Body:  "Test body content",
	}

	md := tmpl.FormatMarkdown()
	if !strings.Contains(md, "## Test Title") {
		t.Errorf("markdown should contain ## title, got: %s", md)
	}
	if !strings.Contains(md, "Test body content") {
		t.Errorf("markdown should contain body, got: %s", md)
	}
}

func TestSeverityColor(t *testing.T) {
	tests := []struct {
		severity models.Severity
		expected string
	}{
		{models.SeverityP1, "#ff0000"},
		{models.SeverityP2, "#ff6600"},
		{models.SeverityP3, "#ffcc00"},
		{models.SeverityP4, "#36a64f"},
		{models.Severity("P5"), "#808080"},
	}

	for _, tt := range tests {
		got := severityColor(tt.severity)
		if got != tt.expected {
			t.Errorf("severityColor(%s) = %s, want %s", tt.severity, got, tt.expected)
		}
	}
}

func TestStatusEmoji(t *testing.T) {
	tests := []struct {
		status   models.IncidentStatus
		expected string
	}{
		{models.StatusOpen, "🔴"},
		{models.StatusInvestigating, "🔍"},
		{models.StatusMitigated, "🟡"},
		{models.StatusResolved, "✅"},
		{models.IncidentStatus("unknown"), "ℹ️"},
	}

	for _, tt := range tests {
		got := statusEmoji(tt.status)
		if got != tt.expected {
			t.Errorf("statusEmoji(%s) = %s, want %s", tt.status, got, tt.expected)
		}
	}
}
