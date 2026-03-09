package slack

import (
	"fmt"
	"strings"

	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	slackapi "github.com/slack-go/slack"
)

// Notifier sends notifications to Slack.
type Notifier struct {
	webhookURL     string
	defaultChannel string
}

// NewNotifier creates a new Slack notifier.
// webhookURL must be a valid Slack webhook (https://hooks.slack.com/...).
func NewNotifier(webhookURL, defaultChannel string) (*Notifier, error) {
	if !strings.HasPrefix(webhookURL, "https://hooks.slack.com/") {
		return nil, fmt.Errorf("invalid Slack webhook URL: must start with https://hooks.slack.com/")
	}
	return &Notifier{
		webhookURL:     webhookURL,
		defaultChannel: defaultChannel,
	}, nil
}

// SendMessage sends a plain text message to the configured Slack channel.
func (n *Notifier) SendMessage(text string) error {
	msg := &slackapi.WebhookMessage{Text: text}
	return slackapi.PostWebhook(n.webhookURL, msg)
}

// NotifyIncidentCreated sends a notification for a new incident.
func (n *Notifier) NotifyIncidentCreated(incident *models.Incident) error {
	severityColor := severityToColor(incident.Severity)

	msg := &slackapi.WebhookMessage{
		Text: fmt.Sprintf("🚨 New Incident: %s", incident.Title),
		Attachments: []slackapi.Attachment{
			{
				Color: severityColor,
				Fields: []slackapi.AttachmentField{
					{Title: "Severity", Value: string(incident.Severity), Short: true},
					{Title: "Status", Value: string(incident.Status), Short: true},
					{Title: "Commander", Value: incident.Commander, Short: true},
					{Title: "ID", Value: incident.ID, Short: true},
				},
				Text: incident.Description,
			},
		},
	}

	return slackapi.PostWebhook(n.webhookURL, msg)
}

// NotifyIncidentUpdate sends a notification for an incident status change.
func (n *Notifier) NotifyIncidentUpdate(incident *models.Incident) error {
	statusEmoji := statusToEmoji(incident.Status)

	msg := &slackapi.WebhookMessage{
		Text: fmt.Sprintf("%s Incident Update: %s", statusEmoji, incident.Title),
		Attachments: []slackapi.Attachment{
			{
				Color: severityToColor(incident.Severity),
				Fields: []slackapi.AttachmentField{
					{Title: "Status", Value: string(incident.Status), Short: true},
					{Title: "Severity", Value: string(incident.Severity), Short: true},
					{Title: "ID", Value: incident.ID, Short: true},
				},
			},
		},
	}

	return slackapi.PostWebhook(n.webhookURL, msg)
}

// NotifyBudgetAlert sends a notification for error budget threshold breach.
func (n *Notifier) NotifyBudgetAlert(report *models.BudgetReport) error {
	color := "#ff0000"
	if report.RemainingPct > 20 {
		color = "#ff9900"
	}

	msg := &slackapi.WebhookMessage{
		Text: fmt.Sprintf("⚠️ Error Budget Alert: %s/%s", report.Service, report.SLOName),
		Attachments: []slackapi.Attachment{
			{
				Color: color,
				Fields: []slackapi.AttachmentField{
					{Title: "Service", Value: report.Service, Short: true},
					{Title: "SLO", Value: report.SLOName, Short: true},
					{Title: "Budget Remaining", Value: fmt.Sprintf("%.1f%%", report.RemainingPct), Short: true},
					{Title: "Trend", Value: report.Trend, Short: true},
				},
			},
		},
	}

	return slackapi.PostWebhook(n.webhookURL, msg)
}

func severityToColor(severity models.Severity) string {
	switch severity {
	case models.SeverityP1:
		return "#ff0000"
	case models.SeverityP2:
		return "#ff9900"
	case models.SeverityP3:
		return "#ffcc00"
	case models.SeverityP4:
		return "#0099ff"
	default:
		return "#cccccc"
	}
}

func statusToEmoji(status models.IncidentStatus) string {
	switch status {
	case models.StatusOpen:
		return "🔴"
	case models.StatusInvestigating:
		return "🔍"
	case models.StatusMitigated:
		return "🟡"
	case models.StatusResolved:
		return "✅"
	default:
		return "ℹ️"
	}
}
