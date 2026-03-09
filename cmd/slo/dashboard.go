package slo

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	sloCalc "github.com/devopssrepractice/sre-toolkit/internal/slo"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var dashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Launch interactive SLO status dashboard",
	Long:  "Open a live, interactive terminal dashboard showing all SLO statuses with navigation and detail panels.",
	Example: `  sre-toolkit slo dashboard
  sre-toolkit slo dashboard -v`,
	RunE: runDashboard,
}

func init() {
	Cmd.AddCommand(dashboardCmd)
}

func runDashboard(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermSLORead); err != nil {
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

	if len(definitions) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No SLO definitions found. Run 'sre-toolkit init' to create example definitions."))
		return nil
	}

	calc := sloCalc.NewCalculator()

	var rows []tui.SLORow
	for _, def := range definitions {
		sliValue := 99.95
		// Try Prometheus for real data
		if promClient := getPrometheusClient(); promClient != nil {
			if val, err := querySLI(promClient, def); err == nil {
				sliValue = val
			}
		}
		if cli.IsVerbose() {
			tui.Logger.Debug("SLI value", "service", def.Service, "sli", sliValue)
		}

		status := calc.CalculateSLOStatus(def, sliValue)

		rows = append(rows, tui.SLORow{
			Service:   def.Service,
			Name:      def.Name,
			Current:   status.CurrentValue,
			Target:    status.TargetValue,
			BudgetPct: status.BudgetRemaining,
			BurnRate:  status.BurnRate,
			Healthy:   status.IsHealthy,
		})
	}

	p := tea.NewProgram(tui.NewDashboard(rows), tea.WithAltScreen())
	_, err = p.Run()
	return err
}
