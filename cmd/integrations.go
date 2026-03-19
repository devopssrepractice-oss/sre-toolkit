package cmd

import (
	"context"
	"fmt"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/integrations/grafana"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/integrations/prometheus"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/tui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var integrationsCmd = &cobra.Command{
	Use:   "integrations",
	Short: "Manage and verify external integrations",
	Long:  "Check connectivity to configured integrations (Prometheus, Grafana, Slack, AWS).",
}

var integrationsCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Verify connectivity to all configured integrations",
	Example: `  # Check all configured integrations
  sre-toolkit integrations check`,
	RunE: runIntegrationsCheck,
}

func init() {
	integrationsCmd.AddCommand(integrationsCheckCmd)
}

func runIntegrationsCheck(cmd *cobra.Command, args []string) error {
	fmt.Println(tui.SectionHeader("🔌", "Integration Health Check"))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	passed := 0
	failed := 0
	skipped := 0

	// Prometheus
	promURL := viper.GetString("integrations.prometheus.url")
	if promURL != "" {
		promClient := prometheus.NewClient(promURL, 5*time.Second)

		authMethod := "none"
		token := viper.GetString("integrations.prometheus.token")
		if token != "" {
			promClient.WithBearerToken(token)
			authMethod = "bearer"
		}
		user := viper.GetString("integrations.prometheus.username")
		pass := viper.GetString("integrations.prometheus.password")
		if user != "" {
			promClient.WithBasicAuth(user, pass)
			authMethod = "basic"
		}

		detail := fmt.Sprintf("%s (auth: %s)", promURL, authMethod)
		if err := promClient.HealthCheck(ctx); err != nil {
			fmt.Println(tui.ValidationFail("Prometheus", []string{err.Error()}))
			failed++
		} else {
			fmt.Println(tui.ValidationPass("Prometheus", detail))
			passed++
		}
	} else {
		fmt.Println(tui.ValidationSkip("Prometheus", "not configured"))
		skipped++
	}

	// Grafana
	grafanaURL := viper.GetString("integrations.grafana.url")
	if grafanaURL != "" {
		token := viper.GetString("integrations.grafana.token")
		if token == "" {
			token = viper.GetString("integrations.grafana.api_key") // backward compat
		}
		grafanaClient := grafana.NewClient(grafanaURL, token)

		authMethod := "none"
		if token != "" {
			authMethod = "service-account-token"
		}

		detail := fmt.Sprintf("%s (auth: %s)", grafanaURL, authMethod)
		if err := grafanaClient.HealthCheck(ctx); err != nil {
			fmt.Println(tui.ValidationFail("Grafana", []string{err.Error()}))
			failed++
		} else {
			fmt.Println(tui.ValidationPass("Grafana", detail))
			passed++
		}
	} else {
		fmt.Println(tui.ValidationSkip("Grafana", "not configured"))
		skipped++
	}

	// Slack
	slackWebhook := viper.GetString("integrations.slack.webhook_url")
	if slackWebhook != "" {
		channel := viper.GetString("integrations.slack.default_channel")
		detail := "webhook configured"
		if channel != "" {
			detail = fmt.Sprintf("webhook → %s", channel)
		}
		fmt.Println(tui.ValidationPass("Slack", detail))
		passed++
	} else {
		fmt.Println(tui.ValidationSkip("Slack", "not configured"))
		skipped++
	}

	// AWS
	awsRegion := viper.GetString("cloud.aws.region")
	awsProfile := viper.GetString("cloud.aws.profile")
	// Try to detect AWS credentials even without config
	var awsOpts []func(*awsconfig.LoadOptions) error
	if awsRegion != "" {
		awsOpts = append(awsOpts, awsconfig.WithRegion(awsRegion))
	}
	if awsProfile != "" {
		awsOpts = append(awsOpts, awsconfig.WithSharedConfigProfile(awsProfile))
	}
	cfg, cfgErr := awsconfig.LoadDefaultConfig(ctx, awsOpts...)
	if cfgErr != nil {
		fmt.Println(tui.ValidationSkip("AWS", "credentials not found"))
		skipped++
	} else {
		stsClient := sts.NewFromConfig(cfg)
		identity, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
		if err != nil {
			fmt.Println(tui.ValidationFail("AWS", []string{err.Error()}))
			failed++
		} else {
			region := cfg.Region
			if region == "" {
				region = "us-east-1"
			}
			detail := fmt.Sprintf("account %s, region %s", safeDeref(identity.Account), region)
			if awsProfile != "" {
				detail += fmt.Sprintf(", profile %s", awsProfile)
			}
			fmt.Println(tui.ValidationPass("AWS", detail))
			passed++
		}
	}

	// PagerDuty
	pdKey := viper.GetString("integrations.pagerduty.routing_key")
	if pdKey != "" {
		// PagerDuty Events API v2 doesn't have a health endpoint, but we verify config is set
		masked := pdKey[:4] + "****"
		fmt.Println(tui.ValidationPass("PagerDuty", fmt.Sprintf("routing key configured (%s)", masked)))
		passed++
	} else {
		fmt.Println(tui.ValidationSkip("PagerDuty", "not configured"))
		skipped++
	}

	// Summary
	fmt.Println()
	summary := fmt.Sprintf("  Results: %s passed, %s failed, %s skipped",
		tui.StatusHealthy.Render(fmt.Sprintf("%d", passed)),
		tui.StatusDanger.Render(fmt.Sprintf("%d", failed)),
		tui.StatusMuted.Render(fmt.Sprintf("%d", skipped)),
	)
	fmt.Println(summary)
	fmt.Print(tui.BrandingFooter())

	if failed > 0 {
		return fmt.Errorf("%d integration(s) failed health check", failed)
	}
	return nil
}
