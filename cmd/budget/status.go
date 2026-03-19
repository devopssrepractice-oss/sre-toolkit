package budget

import (
	"fmt"
	"os"

	"github.com/devopssrepractice-oss/sre-toolkit/internal/cli"
	budgetPkg "github.com/devopssrepractice-oss/sre-toolkit/internal/budget"
	sloCalc "github.com/devopssrepractice-oss/sre-toolkit/internal/slo"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/tui"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var statusService string

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show error budget status dashboard",
	Example: `  sre-toolkit budget status
  sre-toolkit budget status --service api-gateway`,
	RunE: runStatus,
}

func init() {
	statusCmd.Flags().StringVar(&statusService, "service", "", "filter by service name")
}

func runStatus(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermBudgetRead); err != nil {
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
	formatter := output.NewFormatter(cli.GetOutputFormat())

	td := &output.TableData{
		Headers: []string{"SERVICE", "SLO", "TARGET", "BUDGET TOTAL", "CONSUMED", "REMAINING", "TREND"},
	}

	for _, def := range definitions {
		if statusService != "" && def.Service != statusService {
			continue
		}

		report, err := reporter.GenerateReport(def, 99.95) // Demo SLI value
		if err != nil {
			continue
		}

		trendIcon := tui.TrendIcon(report.Trend)

		remaining := fmt.Sprintf("%.1f%% (%.1fmin)", report.RemainingPct, report.BudgetRemaining)
		if report.RemainingPct < 20 {
			remaining = tui.StatusDanger.Render(remaining)
		} else if report.RemainingPct < 50 {
			remaining = tui.StatusWarning.Render(remaining)
		}

		td.Rows = append(td.Rows, []string{
			report.Service,
			report.SLOName,
			fmt.Sprintf("%.2f%%", report.Target),
			fmt.Sprintf("%.1f min", report.BudgetTotal),
			fmt.Sprintf("%.1f%% (%.1fmin)", report.ConsumedPct, report.BudgetConsumed),
			remaining,
			trendIcon,
		})
	}

	fmt.Println(tui.SectionHeader("📊", "Error Budget Status"))
	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}
