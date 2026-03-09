package slo

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/prometheus"
	sloCalc "github.com/devopssrepractice/sre-toolkit/internal/slo"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/devopssrepractice/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	calcService string
	calcSLI     float64
	calcOffline bool
)

var calculateCmd = &cobra.Command{
	Use:   "calculate",
	Short: "Calculate current SLO status",
	Long:  "Compute current SLO status from Prometheus metrics or manual input (--offline).",
	Example: `  sre-toolkit slo calculate --offline --sli-value 99.95
  sre-toolkit slo calculate --offline --sli-value 99.95 --service api-gateway
  sre-toolkit slo calculate -o json`,
	RunE: runCalculate,
}

func init() {
	calculateCmd.Flags().StringVar(&calcService, "service", "", "service name to calculate SLO for")
	calculateCmd.Flags().Float64Var(&calcSLI, "sli-value", 0, "current SLI value for offline calculation (e.g., 99.95)")
	calculateCmd.Flags().BoolVar(&calcOffline, "offline", false, "use manual SLI value instead of Prometheus")
}

func runCalculate(c *cobra.Command, args []string) error {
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
	formatter := output.NewFormatter(cli.GetOutputFormat())

	var results []sloStatusRow
	for _, def := range definitions {
		if calcService != "" && def.Service != calcService {
			continue
		}

		sliValue := calcSLI
		if !calcOffline && sliValue == 0 {
			// Try to query Prometheus for real SLI
			if promClient := getPrometheusClient(); promClient != nil {
				if val, err := querySLI(promClient, def); err == nil {
					sliValue = val
					tui.Logger.Debug("Prometheus SLI", "service", def.Service, "slo", def.Name, "value", fmt.Sprintf("%.4f%%", sliValue))
				} else {
					tui.Logger.Debug("Prometheus query failed, falling back to demo", "service", def.Service, "slo", def.Name, "err", err)
				}
			}
			if sliValue == 0 {
				// Fall back to demo value when no Prometheus configured
				sliValue = 99.95
				tui.Logger.Debug("No Prometheus configured, using demo SLI value", "value", fmt.Sprintf("%.2f%%", sliValue))
			}
		}

		status := calc.CalculateSLOStatus(def, sliValue)

		healthIcon := tui.HealthIcon(status.IsHealthy)

		results = append(results, sloStatusRow{
			Service:   def.Service,
			SLO:       def.Name,
			Current:   fmt.Sprintf("%.3f%%", status.CurrentValue),
			Target:    fmt.Sprintf("%.3f%%", status.TargetValue),
			Budget:    fmt.Sprintf("%.1f%%", status.BudgetRemaining),
			BurnRate:  fmt.Sprintf("%.2fx", status.BurnRate),
			Healthy:   healthIcon,
		})
	}

	if len(results) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No SLOs found for the specified service."))
		return nil
	}

	fmt.Println(tui.SectionHeader("📊", "SLO Status"))

	td := &output.TableData{
		Headers: []string{"SERVICE", "SLO", "CURRENT", "TARGET", "BUDGET LEFT", "BURN RATE", "STATUS"},
		Rows:    make([][]string, len(results)),
	}
	for i, r := range results {
		td.Rows[i] = []string{r.Service, r.SLO, r.Current, r.Target, r.Budget, r.BurnRate, r.Healthy}
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

type sloStatusRow struct {
	Service  string
	SLO      string
	Current  string
	Target   string
	Budget   string
	BurnRate string
	Healthy  string
}

// getPrometheusClient returns a configured Prometheus client, or nil if not configured.
func getPrometheusClient() *prometheus.Client {
	promURL := viper.GetString("integrations.prometheus.url")
	if promURL == "" {
		return nil
	}

	timeout := viper.GetDuration("integrations.prometheus.timeout")
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	client := prometheus.NewClient(promURL, timeout)

	if token := viper.GetString("integrations.prometheus.token"); token != "" {
		client.WithBearerToken(token)
	} else if user := viper.GetString("integrations.prometheus.username"); user != "" {
		client.WithBasicAuth(user, viper.GetString("integrations.prometheus.password"))
	}

	return client
}

// querySLI queries Prometheus for the SLI value of an SLO definition.
// Returns the SLI as a percentage (e.g., 99.95).
func querySLI(client *prometheus.Client, def models.SLODefinition) (float64, error) {
	if def.SLI.GoodQuery == "" || def.SLI.TotalQuery == "" {
		return 0, fmt.Errorf("SLO %s/%s missing good_query or total_query", def.Service, def.Name)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	good, err := client.QueryScalar(ctx, def.SLI.GoodQuery)
	if err != nil {
		return 0, fmt.Errorf("querying good events: %w", err)
	}

	total, err := client.QueryScalar(ctx, def.SLI.TotalQuery)
	if err != nil {
		return 0, fmt.Errorf("querying total events: %w", err)
	}

	if total == 0 {
		return 0, fmt.Errorf("total events is zero — no traffic")
	}

	sli := (good / total) * 100.0
	return sli, nil
}
