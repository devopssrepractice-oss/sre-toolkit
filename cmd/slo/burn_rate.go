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
	burnService string
	burnWindow  string
)

var burnRateCmd = &cobra.Command{
	Use:   "burn-rate",
	Short: "Calculate error budget burn rate",
	Long:  "Calculate multi-window burn rate for a service's SLO, showing alert severity per window.",
	Example: `  sre-toolkit slo burn-rate --service api --window 30d
  sre-toolkit slo burn-rate --service api -o json`,
	RunE: runBurnRate,
}

func init() {
	burnRateCmd.Flags().StringVar(&burnService, "service", "", "service name (required)")
	burnRateCmd.Flags().StringVar(&burnWindow, "window", "30d", "evaluation window (e.g., 1d, 7d, 30d)")
	_ = burnRateCmd.MarkFlagRequired("service")
}

func runBurnRate(c *cobra.Command, args []string) error {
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

	calc := sloCalc.NewCalculator()
	formatter := output.NewFormatter(cli.GetOutputFormat())

	found := false
	for _, def := range definitions {
		if def.Service != burnService {
			continue
		}
		found = true

		// Query error rates from Prometheus, or fall back to demo values
		errorRates := queryErrorRates(def)

		result := calc.CalculateMultiWindowBurnRate(def, errorRates)

		fmt.Println(tui.SectionHeader("🔥", fmt.Sprintf("Burn Rate: %s / %s (target: %.1f%%)", def.Service, def.Name, def.Target)))

		td := &output.TableData{
			Headers: []string{"WINDOW", "DURATION", "ERROR RATE", "BURN RATE", "SEVERITY"},
			Rows:    make([][]string, len(result.Windows)),
		}

		for i, w := range result.Windows {
			severity := tui.BurnRateSeverity(w.Severity)

			td.Rows[i] = []string{
				w.Window,
				w.Duration,
				fmt.Sprintf("%.4f%%", w.ErrorRate*100),
				fmt.Sprintf("%.2fx", w.BurnRate),
				severity,
			}
		}

		if err := formatter.Format(os.Stdout, td); err != nil {
			return err
		}

		if result.AlertFiring {
			fmt.Println()
			fmt.Println(tui.StatusDanger.Render("⚠️  Alert: Burn rate exceeds threshold!"))
		} else {
			fmt.Println()
			fmt.Println(tui.StatusHealthy.Render("✅ All burn rates within acceptable ranges"))
		}
		fmt.Print(tui.BrandingFooter())
	}

	if !found {
		return fmt.Errorf("no SLO definitions found for service %q", burnService)
	}

	return nil
}

// queryErrorRates tries to compute error rates from Prometheus for multiple windows.
// Falls back to demo values if Prometheus is not configured or queries fail.
func queryErrorRates(def models.SLODefinition) map[string]float64 {
	promClient := getPrometheusClient()
	if promClient == nil {
		if cli.IsVerbose() {
			tui.Logger.Debug("No Prometheus configured, using demo error rates")
		}
		return demoErrorRates()
	}

	if def.SLI.GoodQuery == "" || def.SLI.TotalQuery == "" {
		return demoErrorRates()
	}

	windows := map[string]string{
		"1h":  "1h",
		"6h":  "6h",
		"1d":  "1d",
		"3d":  "3d",
		"30d": "30d",
	}

	errorRates := make(map[string]float64)
	for label, window := range windows {
		rate, err := queryWindowErrorRate(promClient, def, window)
		if err != nil {
			if cli.IsVerbose() {
				tui.Logger.Debug("Prometheus query failed", "window", window, "err", err)
			}
			errorRates[label] = 0.0005 // fallback
			continue
		}
		errorRates[label] = rate
	}

	return errorRates
}

func queryWindowErrorRate(client *prometheus.Client, def models.SLODefinition, window string) (float64, error) {
	// Replace the [5m] range in queries with the specified window
	goodQuery := replaceRange(def.SLI.GoodQuery, window)
	totalQuery := replaceRange(def.SLI.TotalQuery, window)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	good, err := client.QueryScalar(ctx, goodQuery)
	if err != nil {
		return 0, err
	}

	total, err := client.QueryScalar(ctx, totalQuery)
	if err != nil {
		return 0, err
	}

	if total == 0 {
		return 0, fmt.Errorf("total is zero")
	}

	errorRate := 1.0 - (good / total)
	if errorRate < 0 {
		errorRate = 0
	}
	return errorRate, nil
}

// replaceRange replaces [Xm/h/d] range selectors in PromQL with the given window.
func replaceRange(query, window string) string {
	// Find patterns like [5m], [1h], [30d] and replace with [window]
	result := query
	for i := 0; i < len(result); i++ {
		if result[i] == '[' {
			for j := i + 1; j < len(result); j++ {
				if result[j] == ']' {
					result = result[:i+1] + window + result[j:]
					break
				}
			}
		}
	}
	return result
}

func demoErrorRates() map[string]float64 {
	return map[string]float64{
		"1h":  0.0005,
		"6h":  0.0008,
		"1d":  0.0006,
		"3d":  0.0007,
		"30d": 0.0005,
	}
}
