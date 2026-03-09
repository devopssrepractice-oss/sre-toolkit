package incident

import (
	"context"
	"fmt"
	"time"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	incidentPkg "github.com/devopssrepractice/sre-toolkit/internal/incident"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/pagerduty"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	escalateID string
)

var escalateCmd = &cobra.Command{
	Use:   "escalate",
	Short: "Escalate an incident via PagerDuty and Slack",
	Long: `Escalate an incident by triggering a PagerDuty alert and sending a Slack
notification. P1/P2 incidents are escalated as critical/error severity.`,
	Example: `  sre-toolkit incident escalate --id inc-abc12345`,
	RunE:    runEscalate,
}

func init() {
	escalateCmd.Flags().StringVar(&escalateID, "id", "", "incident ID to escalate (required)")
	_ = escalateCmd.MarkFlagRequired("id")
}

func runEscalate(cmd *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermIncidentUpdate); err != nil {
		return err
	}

	store, err := getStore()
	if err != nil {
		return err
	}

	mgr := incidentPkg.NewManager(store)

	incident, err := mgr.Get(escalateID)
	if err != nil {
		return fmt.Errorf("loading incident: %w", err)
	}

	if incident.Status == models.StatusResolved {
		return fmt.Errorf("cannot escalate a resolved incident")
	}

	pdSeverity := mapSeverity(incident.Severity)

	// PagerDuty escalation
	pdKey := viper.GetString("integrations.pagerduty.routing_key")
	if pdKey != "" {
		pdClient := pagerduty.NewClient(pdKey)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		summary := fmt.Sprintf("[%s] %s", incident.Severity, incident.Title)
		details := map[string]interface{}{
			"incident_id": incident.ID,
			"severity":    string(incident.Severity),
			"status":      string(incident.Status),
			"commander":   incident.Commander,
		}

		resp, err := pdClient.Trigger(ctx, summary, "sre-toolkit", pdSeverity, incident.ID, details)
		if err != nil {
			tui.Logger.Error("PagerDuty escalation failed", "err", err)
		} else {
			fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("  PagerDuty alert triggered (dedup: %s)", resp.DedupKey)))
		}
	} else if cli.IsVerbose() {
		tui.Logger.Debug("PagerDuty not configured (set integrations.pagerduty.routing_key)")
	}

	// Slack escalation
	if notifier := getSlackNotifier(); notifier != nil {
		msg := fmt.Sprintf("🚨 *Incident Escalated* — [%s] %s\nID: %s | Commander: %s | Status: %s",
			incident.Severity, incident.Title, incident.ID, incident.Commander, incident.Status)
		if err := notifier.SendMessage(msg); err != nil {
			tui.Logger.Error("Slack notification failed", "err", err)
		} else {
			fmt.Println(tui.StatusHealthy.Render("  Slack notification sent"))
		}
	}

	// Add timeline entry
	_, err = mgr.AddNote(incident.ID, fmt.Sprintf("Incident escalated (PagerDuty: %s)", pdSeverity), "sre-toolkit")
	if err != nil {
		return fmt.Errorf("adding escalation note: %w", err)
	}

	fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("  Incident %s escalated", incident.ID)))
	return nil
}

func mapSeverity(s models.Severity) pagerduty.Severity {
	switch s {
	case models.SeverityP1:
		return pagerduty.SeverityCritical
	case models.SeverityP2:
		return pagerduty.SeverityError
	case models.SeverityP3:
		return pagerduty.SeverityWarning
	default:
		return pagerduty.SeverityInfo
	}
}
