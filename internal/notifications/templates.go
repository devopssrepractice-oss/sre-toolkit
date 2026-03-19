package notifications

import (
	"fmt"
	"strings"

	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
)

// Template defines a notification message template.
type Template struct {
	Title   string
	Body    string
	Color   string
}

// RenderIncident returns a formatted notification for an incident event.
func RenderIncident(eventType EventType, incident *models.Incident) Template {
	switch eventType {
	case EventIncidentCreated:
		return Template{
			Title: fmt.Sprintf("🚨 New %s Incident: %s", incident.Severity, incident.Title),
			Body: fmt.Sprintf(
				"**Severity:** %s\n**Commander:** %s\n**Status:** %s\n\n%s",
				incident.Severity, incident.Commander, incident.Status, incident.Description,
			),
			Color: severityColor(incident.Severity),
		}
	case EventIncidentUpdated:
		return Template{
			Title: fmt.Sprintf("%s Incident Updated: %s", statusEmoji(incident.Status), incident.Title),
			Body: fmt.Sprintf(
				"**Status:** %s\n**Severity:** %s\n**ID:** %s",
				incident.Status, incident.Severity, incident.ID,
			),
			Color: severityColor(incident.Severity),
		}
	case EventIncidentResolved:
		var duration string
		if incident.ResolvedAt != nil {
			duration = incident.ResolvedAt.Sub(incident.CreatedAt).Round(1e9).String()
		}
		return Template{
			Title: fmt.Sprintf("✅ Incident Resolved: %s", incident.Title),
			Body: fmt.Sprintf(
				"**Duration:** %s\n**Commander:** %s\n**Timeline entries:** %d",
				duration, incident.Commander, len(incident.Timeline),
			),
			Color: "#36a64f",
		}
	default:
		return Template{
			Title: fmt.Sprintf("Incident: %s", incident.Title),
			Body:  incident.Description,
		}
	}
}

// RenderBudgetAlert returns a formatted notification for a budget alert.
func RenderBudgetAlert(report *models.BudgetReport) Template {
	urgency := "⚠️"
	color := "#ff9900"
	if report.RemainingPct < 10 {
		urgency = "🔴"
		color = "#ff0000"
	}

	return Template{
		Title: fmt.Sprintf("%s Error Budget Alert: %s/%s", urgency, report.Service, report.SLOName),
		Body: fmt.Sprintf(
			"**Budget Remaining:** %.1f%%\n**Consumed:** %.1f%%\n**Trend:** %s\n**Window:** %s",
			report.RemainingPct, report.ConsumedPct, report.Trend, report.Window,
		),
		Color: color,
	}
}

func severityColor(s models.Severity) string {
	colors := map[models.Severity]string{
		models.SeverityP1: "#ff0000",
		models.SeverityP2: "#ff6600",
		models.SeverityP3: "#ffcc00",
		models.SeverityP4: "#36a64f",
	}
	if c, ok := colors[s]; ok {
		return c
	}
	return "#808080"
}

func statusEmoji(s models.IncidentStatus) string {
	emojis := map[models.IncidentStatus]string{
		models.StatusOpen:          "🔴",
		models.StatusInvestigating: "🔍",
		models.StatusMitigated:     "🟡",
		models.StatusResolved:      "✅",
	}
	if e, ok := emojis[s]; ok {
		return e
	}
	return "ℹ️"
}

// FormatMarkdown renders a template as a plain markdown string.
func (t Template) FormatMarkdown() string {
	var sb strings.Builder
	sb.WriteString("## ")
	sb.WriteString(t.Title)
	sb.WriteString("\n\n")
	sb.WriteString(t.Body)
	return sb.String()
}
