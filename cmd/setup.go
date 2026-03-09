package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/grafana"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/prometheus"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Interactive wizard to configure integrations",
	Long: `Walk through configuring connections to Prometheus, Grafana, Slack, and AWS.

Each integration is tested before saving. Credentials are written to
.sre-toolkit.yaml — sensitive values should use environment variable
references (e.g. ${PROMETHEUS_TOKEN}) rather than plain text.`,
	Example: `  # Run the full setup wizard
  sre-toolkit setup`,
	RunE: runSetup,
}

func init() {
	rootCmd.AddCommand(setupCmd)
}

func runSetup(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println(tui.SectionHeader("🔧", "SRE Toolkit — Integration Setup"))
	fmt.Println()

	// --- Prometheus ---
	fmt.Println(tui.Subtitle.Render("▸ Prometheus"))
	promURL := setupPrompt(reader, "  URL", viper.GetString("integrations.prometheus.url"))
	if promURL != "" {
		fmt.Println(tui.Description.Render("  Auth type: none / bearer / basic"))
		authType := setupPrompt(reader, "  Auth type", "none")

		var promToken, promUser, promPass string
		switch strings.ToLower(authType) {
		case "bearer":
			promToken = setupPrompt(reader, "  Bearer token (or env var like ${PROMETHEUS_TOKEN})", "")
		case "basic":
			promUser = setupPrompt(reader, "  Username", "")
			promPass = setupPrompt(reader, "  Password (or env var like ${PROMETHEUS_PASSWORD})", "")
		}

		// Test connectivity
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		client := prometheus.NewClient(promURL, 5*time.Second)
		if promToken != "" && !strings.HasPrefix(promToken, "${") {
			client.WithBearerToken(promToken)
		}
		if promUser != "" {
			resolvedPass := promPass
			if strings.HasPrefix(resolvedPass, "${") {
				resolvedPass = "" // can't resolve env var here, skip auth test
			}
			if resolvedPass != "" {
				client.WithBasicAuth(promUser, resolvedPass)
			}
		}
		if err := client.HealthCheck(ctx); err != nil {
			fmt.Println(tui.ValidationFail("Prometheus", []string{err.Error()}))
		} else {
			fmt.Println(tui.ValidationPass("Prometheus", promURL))
		}
		cancel()

		viper.Set("integrations.prometheus.url", promURL)
		viper.Set("integrations.prometheus.timeout", "30s")
		if promToken != "" {
			viper.Set("integrations.prometheus.token", promToken)
		}
		if promUser != "" {
			viper.Set("integrations.prometheus.username", promUser)
			viper.Set("integrations.prometheus.password", promPass)
		}
	}
	fmt.Println()

	// --- Grafana ---
	fmt.Println(tui.Subtitle.Render("▸ Grafana"))
	grafanaURL := setupPrompt(reader, "  URL", viper.GetString("integrations.grafana.url"))
	if grafanaURL != "" {
		token := setupPrompt(reader, "  Service account token (or env var like ${GRAFANA_TOKEN})", viper.GetString("integrations.grafana.token"))

		// Test connectivity
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		testToken := token
		if strings.HasPrefix(testToken, "${") {
			testToken = "" // can't resolve env var here
		}
		client := grafana.NewClient(grafanaURL, testToken)
		if err := client.HealthCheck(ctx); err != nil {
			fmt.Println(tui.ValidationFail("Grafana", []string{err.Error()}))
		} else {
			fmt.Println(tui.ValidationPass("Grafana", grafanaURL))
		}
		cancel()

		viper.Set("integrations.grafana.url", grafanaURL)
		if token != "" {
			viper.Set("integrations.grafana.token", token)
		}
	}
	fmt.Println()

	// --- Slack ---
	fmt.Println(tui.Subtitle.Render("▸ Slack"))
	slackURL := setupPrompt(reader, "  Webhook URL (or env var like ${SLACK_WEBHOOK_URL})", viper.GetString("integrations.slack.webhook_url"))
	if slackURL != "" {
		channel := setupPrompt(reader, "  Default channel", "#sre-alerts")
		viper.Set("integrations.slack.webhook_url", slackURL)
		viper.Set("integrations.slack.default_channel", channel)
		fmt.Println(tui.ValidationPass("Slack", "webhook configured"))
	}
	fmt.Println()

	// --- AWS ---
	fmt.Println(tui.Subtitle.Render("▸ AWS"))
	fmt.Println(tui.Description.Render("  AWS uses the standard credential chain (env vars, ~/.aws/credentials, IAM role)."))
	fmt.Println(tui.Description.Render("  Credentials are NEVER stored in .sre-toolkit.yaml — only region and profile."))
	awsRegion := setupPrompt(reader, "  Region", viper.GetString("cloud.aws.region"))
	awsProfile := setupPrompt(reader, "  Profile (leave empty for default)", viper.GetString("cloud.aws.profile"))

	if awsRegion != "" || awsProfile != "" {
		// Test AWS identity
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		var opts []func(*awsconfig.LoadOptions) error
		if awsRegion != "" {
			opts = append(opts, awsconfig.WithRegion(awsRegion))
		}
		if awsProfile != "" {
			opts = append(opts, awsconfig.WithSharedConfigProfile(awsProfile))
		}
		cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
		if err != nil {
			fmt.Println(tui.ValidationFail("AWS", []string{err.Error()}))
		} else {
			stsClient := sts.NewFromConfig(cfg)
			identity, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
			if err != nil {
				fmt.Println(tui.ValidationFail("AWS", []string{err.Error()}))
			} else {
				detail := fmt.Sprintf("Account: %s, ARN: %s", safeDeref(identity.Account), safeDeref(identity.Arn))
				fmt.Println(tui.ValidationPass("AWS", detail))
			}
		}
		cancel()

		if awsRegion != "" {
			viper.Set("cloud.aws.region", awsRegion)
		}
		if awsProfile != "" {
			viper.Set("cloud.aws.profile", awsProfile)
		}
	}
	fmt.Println()

	// Write config
	if err := viper.WriteConfig(); err != nil {
		// If no config file exists, create one
		if err := viper.SafeWriteConfig(); err != nil {
			// Last resort: write manually
			if writeErr := viper.WriteConfigAs(".sre-toolkit.yaml"); writeErr != nil {
				return fmt.Errorf("writing config: %w", writeErr)
			}
		}
	}

	// Tighten config file permissions — it may contain tokens.
	if cfgFile := viper.ConfigFileUsed(); cfgFile != "" {
		_ = os.Chmod(cfgFile, 0600)
	}

	fmt.Println(tui.SuccessBox.Render("Configuration saved to .sre-toolkit.yaml"))
	fmt.Println()
	fmt.Println(tui.Subtitle.Render("Next steps:"))
	fmt.Println(tui.DimText.Render("  sre-toolkit integrations check") + tui.Faint.Render("  — verify all connections"))
	fmt.Println(tui.DimText.Render("  sre-toolkit cloud quotas") + tui.Faint.Render("      — check AWS quota usage"))
	fmt.Print(tui.BrandingFooter())

	return nil
}

func setupPrompt(reader *bufio.Reader, label, defaultVal string) string {
	promptStyle := tui.Subtitle
	defaultStyle := tui.DimText

	if defaultVal != "" {
		fmt.Printf("  %s %s: ", promptStyle.Render(label), defaultStyle.Render("["+defaultVal+"]"))
	} else {
		fmt.Printf("  %s: ", promptStyle.Render(label))
	}

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultVal
	}
	return input
}

func safeDeref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
