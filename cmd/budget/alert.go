package budget

import (
	"fmt"

	budgetPkg "github.com/devopssrepractice/sre-toolkit/internal/budget"
	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/slack"
	sloCalc "github.com/devopssrepractice/sre-toolkit/internal/slo"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	alertThreshold float64
	alertNotify    bool
)

var alertCmd = &cobra.Command{
	Use:   "alert",
	Short: "Check error budget thresholds and alert",
	Example: `  sre-toolkit budget alert --threshold 80
  sre-toolkit budget alert --threshold 50`,
	RunE: runAlert,
}

func init() {
	alertCmd.Flags().Float64Var(&alertThreshold, "threshold", 80, "alert when budget consumed exceeds this percentage")
	alertCmd.Flags().BoolVar(&alertNotify, "notify", false, "send Slack notification for threshold breaches")
}

func runAlert(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermBudgetWrite); err != nil {
		return err
	}

	defsDir := viper.GetString("slo.definitions_dir")
	if defsDir == "" {
		defsDir = "./slos"
	}

	definitions, err := sloCalc.LoadDefinitions(defsDir)
	if err != nil {
		return fmt.Errorf("loading SLO definitions: %w", err)
	}

	reporter := budgetPkg.NewReporter()

	fmt.Println(tui.SectionHeader("⚠️", "Error Budget Alerts"))

	alertCount := 0
	for _, def := range definitions {
		report, err := reporter.GenerateReport(def, 99.95)
		if err != nil {
			continue
		}

		if reporter.CheckThreshold(report, alertThreshold) {
			alertCount++
			fmt.Println(tui.StatusDanger.Render(fmt.Sprintf("🚨 ALERT: %s/%s — Budget consumed: %.1f%% (threshold: %.0f%%)",
				report.Service, report.SLOName, report.ConsumedPct, alertThreshold)))

			// Send Slack notification if --notify is set
			if alertNotify {
				if notifier := getSlackNotifier(); notifier != nil {
					if err := notifier.NotifyBudgetAlert(report); err != nil {
						if cli.IsVerbose() {
							tui.Logger.Error("Slack notification failed", "err", err)
						}
					}
				}
			}
		} else {
			fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("✅ OK:    %s/%s — Budget consumed: %.1f%%",
				report.Service, report.SLOName, report.ConsumedPct)))
		}
	}

	fmt.Println()
	if alertCount > 0 {
		return fmt.Errorf("%d SLO(s) exceeded budget threshold", alertCount)
	}
	fmt.Println(tui.StatusHealthy.Render("All SLOs within budget thresholds."))
	fmt.Print(tui.BrandingFooter())
	return nil
}

// getSlackNotifier returns a Slack notifier if configured, or nil.
func getSlackNotifier() *slack.Notifier {
	webhookURL := viper.GetString("integrations.slack.webhook_url")
	if webhookURL == "" {
		return nil
	}
	channel := viper.GetString("integrations.slack.default_channel")
	notifier, err := slack.NewNotifier(webhookURL, channel)
	if err != nil {
		return nil
	}
	return notifier
}
