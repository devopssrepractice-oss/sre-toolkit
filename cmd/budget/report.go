package budget

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	budgetPkg "github.com/devopssrepractice-oss/sre-toolkit/internal/budget"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/cli"
	sloCalc "github.com/devopssrepractice-oss/sre-toolkit/internal/slo"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/tui"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var reportFormat string

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate error budget report",
	Example: `  sre-toolkit budget report --format md
  sre-toolkit budget report --format json`,
	RunE: runReport,
}

func init() {
	reportCmd.Flags().StringVar(&reportFormat, "format", "md", "report format: md, json")
}

func runReport(c *cobra.Command, args []string) error {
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

	if reportFormat == "md" {
		var sb strings.Builder
		sb.WriteString("# Error Budget Report\n")
		sb.WriteString(fmt.Sprintf("**Generated:** %s\n\n", time.Now().Format(time.RFC3339)))

		for _, def := range definitions {
			report, err := reporter.GenerateReport(def, 99.95)
			if err != nil {
				continue
			}

			sb.WriteString(fmt.Sprintf("## %s / %s\n\n", report.Service, report.SLOName))
			sb.WriteString("| Metric | Value |\n")
			sb.WriteString("|--------|-------|\n")
			sb.WriteString(fmt.Sprintf("| Target | %.2f%% |\n", report.Target))
			sb.WriteString(fmt.Sprintf("| Window | %s |\n", report.Window))
			sb.WriteString(fmt.Sprintf("| Budget Total | %.1f minutes |\n", report.BudgetTotal))
			sb.WriteString(fmt.Sprintf("| Budget Consumed | %.1f%% (%.1f min) |\n", report.ConsumedPct, report.BudgetConsumed))
			sb.WriteString(fmt.Sprintf("| Budget Remaining | %.1f%% (%.1f min) |\n", report.RemainingPct, report.BudgetRemaining))
			sb.WriteString(fmt.Sprintf("| Trend | %s |\n\n", report.Trend))
		}

		renderer, err := glamour.NewTermRenderer(glamour.WithAutoStyle())
		if err != nil {
			fmt.Print(sb.String())
			return nil
		}
		rendered, err := renderer.Render(sb.String())
		if err != nil {
			fmt.Print(sb.String())
			return nil
		}
		fmt.Print(rendered)
		return nil
	}

	// JSON output
	var reports []interface{}
	for _, def := range definitions {
		report, err := reporter.GenerateReport(def, 99.95)
		if err != nil {
			continue
		}
		reports = append(reports, report)
	}

	data, err := json.Marshal(reports)
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}
	fmt.Fprintln(os.Stdout, string(data))
	fmt.Print(tui.BrandingFooter())
	return nil
}
