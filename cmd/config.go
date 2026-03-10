package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	"github.com/devopssrepractice/sre-toolkit/internal/config"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configuration management",
}

var configAuditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Audit configuration for security issues",
	Long: `Check configuration files for common security problems:
  — plaintext secrets or tokens
  — insecure URL schemes (non-HTTPS for external services)
  — overly permissive file permissions
  — invalid or missing values`,
	Example: `  sre-toolkit config audit`,
	RunE:    runConfigAudit,
}

func init() {
	configCmd.AddCommand(configAuditCmd)
	rootCmd.AddCommand(configCmd)
}

func runConfigAudit(cmd *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermConfigWrite); err != nil {
		return err
	}

	var warnings []string
	var passed []string

	// 1. Check config file permissions
	cfgFile := viper.ConfigFileUsed()
	if cfgFile != "" {
		info, err := os.Stat(cfgFile)
		if err == nil {
			perm := info.Mode().Perm()
			if perm&0077 != 0 {
				warnings = append(warnings, fmt.Sprintf("Config file %s has overly permissive mode %o (should be 0600)", cfgFile, perm))
			} else {
				passed = append(passed, fmt.Sprintf("Config file permissions: %o", perm))
			}
		}
	} else {
		passed = append(passed, "No config file found (using defaults)")
	}

	// 2. Strict structural validation (unknown keys, type mismatches)
	structProblems := config.ValidateStructure()
	for _, p := range structProblems {
		warnings = append(warnings, p)
	}
	if len(structProblems) == 0 {
		passed = append(passed, "Config structure valid")
	}

	// 3. Load and validate config values
	cfg, err := config.Load()
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("Config validation failed: %v", err))
	} else {
		passed = append(passed, "Config values valid")

		// 4. Check for plaintext secrets
		if t := cfg.Integrations.Prometheus.Token; t != "" && !strings.HasPrefix(t, "${") {
			warnings = append(warnings, "Prometheus token appears to be a plaintext value (use ${ENV_VAR} reference)")
		}
		if p := cfg.Integrations.Prometheus.Password; p != "" && !strings.HasPrefix(p, "${") {
			warnings = append(warnings, "Prometheus password appears to be a plaintext value (use ${ENV_VAR} reference)")
		}
		if t := cfg.Integrations.Grafana.Token; t != "" && !strings.HasPrefix(t, "${") {
			warnings = append(warnings, "Grafana token appears to be a plaintext value (use ${ENV_VAR} reference)")
		}
		if k := cfg.Integrations.Grafana.APIKey; k != "" {
			warnings = append(warnings, "Grafana api_key is deprecated — migrate to service account token")
		}
		if w := cfg.Integrations.Slack.WebhookURL; w != "" && !strings.HasPrefix(w, "${") {
			warnings = append(warnings, "Slack webhook URL is stored as plaintext (consider ${SLACK_WEBHOOK_URL} reference)")
		}

		// 5. Check URL schemes
		if u := cfg.Integrations.Prometheus.URL; u != "" && !strings.HasPrefix(u, "${") && !strings.HasPrefix(u, "https://") {
			warnings = append(warnings, fmt.Sprintf("Prometheus URL uses non-HTTPS scheme: %s", u))
		} else if u != "" {
			passed = append(passed, "Prometheus URL uses HTTPS")
		}

		if u := cfg.Integrations.Grafana.URL; u != "" && !strings.HasPrefix(u, "${") && !strings.HasPrefix(u, "https://") {
			warnings = append(warnings, fmt.Sprintf("Grafana URL uses non-HTTPS scheme: %s", u))
		} else if u != "" {
			passed = append(passed, "Grafana URL uses HTTPS")
		}
	}

	// Print results
	fmt.Println(tui.SectionHeader("🔒", "Configuration Security Audit"))
	fmt.Println()

	if len(passed) > 0 {
		for _, p := range passed {
			fmt.Println(tui.ValidationPass(p, ""))
		}
		fmt.Println()
	}

	if len(warnings) > 0 {
		for _, w := range warnings {
			fmt.Println(tui.StatusWarning.Render("  ⚠️  " + w))
		}
		fmt.Println()
		fmt.Println(tui.StatusWarning.Render(fmt.Sprintf("  Found %d warning(s)", len(warnings))))
		return fmt.Errorf("%d security warning(s) found", len(warnings))
	}

	fmt.Println(tui.StatusHealthy.Render("  No security issues found ✨"))
	return nil
}
