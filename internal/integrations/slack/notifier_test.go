package slack

import (
	"testing"

	"github.com/devopssrepractice/sre-toolkit/pkg/models"
)

// NOTE: We can't integration-test against real Slack without a live webhook.
// These tests verify the construction and structural logic of the notifier.
// The actual slackapi.PostWebhook calls would fail without a real endpoint.

// =============================================================================
// NewNotifier
// =============================================================================

func TestNewNotifier(t *testing.T) {
	n, err := NewNotifier("https://hooks.slack.com/services/xxx", "#alerts")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.webhookURL != "https://hooks.slack.com/services/xxx" {
		t.Errorf("webhookURL: %q", n.webhookURL)
	}
	if n.defaultChannel != "#alerts" {
		t.Errorf("defaultChannel: %q", n.defaultChannel)
	}
}

func TestNewNotifier_InvalidURL(t *testing.T) {
	_, err := NewNotifier("https://evil.com/webhook", "#alerts")
	if err == nil {
		t.Fatal("expected error for non-Slack webhook URL")
	}
}

// =============================================================================
// severityToColor (internal helper)
// =============================================================================

func TestSeverityToColor(t *testing.T) {
	tests := []struct {
		severity models.Severity
		want     string
	}{
		{models.SeverityP1, "#ff0000"},
		{models.SeverityP2, "#ff9900"},
		{models.SeverityP3, "#ffcc00"},
		{models.SeverityP4, "#0099ff"},
		{models.Severity("P5"), "#cccccc"},
	}

	for _, tt := range tests {
		t.Run(string(tt.severity), func(t *testing.T) {
			got := severityToColor(tt.severity)
			if got != tt.want {
				t.Errorf("severityToColor(%q) = %q, want %q", tt.severity, got, tt.want)
			}
		})
	}
}

// =============================================================================
// statusToEmoji (internal helper)
// =============================================================================

func TestStatusToEmoji(t *testing.T) {
	tests := []struct {
		status models.IncidentStatus
		want   string
	}{
		{models.StatusOpen, "🔴"},
		{models.StatusInvestigating, "🔍"},
		{models.StatusMitigated, "🟡"},
		{models.StatusResolved, "✅"},
		{models.IncidentStatus("unknown"), "ℹ️"},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			got := statusToEmoji(tt.status)
			if got != tt.want {
				t.Errorf("statusToEmoji(%q) = %q, want %q", tt.status, got, tt.want)
			}
		})
	}
}
