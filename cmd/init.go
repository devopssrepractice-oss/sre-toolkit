package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize SRE Toolkit in the current project",
	Long:  "Scaffold a .sre-toolkit.yaml configuration file and directory structure for your project.",
	Example: `  sre-toolkit init`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println(tui.SectionHeader("🔧", "SRE Toolkit — Project Initialization"))
	fmt.Println()

	projectName := prompt(reader, "Project name", "my-service")
	teamName := prompt(reader, "Team name", "platform-engineering")
	prometheusURL := prompt(reader, "Prometheus URL (leave empty to skip)", "")
	slackWebhook := prompt(reader, "Slack webhook URL (leave empty to skip)", "")
	awsRegion := prompt(reader, "AWS region (leave empty to skip)", "")
	awsProfile := prompt(reader, "AWS profile (leave empty for default)", "")

	// Create directories
	dirs := []string{"slos", "runbooks"}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0750); err != nil {
			return fmt.Errorf("creating directory %s: %w", d, err)
		}
	}

	// Generate config
	config := generateConfig(projectName, teamName, prometheusURL, slackWebhook, awsRegion, awsProfile)

	if err := os.WriteFile(".sre-toolkit.yaml", []byte(config), 0600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	// Create example SLO definition
	exampleSLO := `# Example SLO definition
# See: https://github.com/devopssrepractice/sre-toolkit/docs/slo-calculator.md
slos:
  - name: api-availability
    service: api-gateway
    sli:
      type: availability
      good_query: "sum(rate(http_requests_total{status!~'5..'}[5m]))"
      total_query: "sum(rate(http_requests_total[5m]))"
    target: 99.9
    window: 30d
`
	if err := os.WriteFile("slos/example.yaml", []byte(exampleSLO), 0600); err != nil {
		return fmt.Errorf("writing example SLO: %w", err)
	}

	// Create example runbook
	exampleRunbook := `# Example runbook
# See: https://github.com/devopssrepractice/sre-toolkit/docs/runbook-engine.md
name: restart-service
description: Restart a Kubernetes deployment with health verification
params:
  - name: namespace
    default: default
  - name: deployment
    required: true

steps:
  - name: Verify deployment exists
    type: shell
    command: kubectl get deployment {{ .deployment }} -n {{ .namespace }}

  - name: Approve restart
    type: manual
    message: "About to restart {{ .deployment }} in {{ .namespace }}. Continue?"

  - name: Restart deployment
    type: shell
    command: kubectl rollout restart deployment/{{ .deployment }} -n {{ .namespace }}

  - name: Wait for rollout
    type: shell
    command: kubectl rollout status deployment/{{ .deployment }} -n {{ .namespace }} --timeout=300s

rollback:
  - name: Check rollout history
    type: shell
    command: kubectl rollout history deployment/{{ .deployment }} -n {{ .namespace }}
`
	if err := os.WriteFile("runbooks/restart-service.yaml", []byte(exampleRunbook), 0600); err != nil {
		return fmt.Errorf("writing example runbook: %w", err)
	}

	fmt.Println()
	fmt.Println(tui.SuccessBox.Render("SRE Toolkit initialized successfully!"))
	fmt.Println()

	fmt.Println(tui.Subtitle.Render("Created:"))
	fmt.Println(tui.StatusInfo.Render("  .sre-toolkit.yaml") + tui.Faint.Render("          — project configuration"))
	fmt.Println(tui.StatusInfo.Render("  slos/example.yaml") + tui.Faint.Render("           — example SLO definition"))
	fmt.Println(tui.StatusInfo.Render("  runbooks/restart-service.yaml") + tui.Faint.Render(" — example runbook"))
	fmt.Println()
	fmt.Println(tui.Subtitle.Render("Next steps:"))
	fmt.Println(tui.DimText.Render("  sre-toolkit slo validate") + tui.Faint.Render("    — validate SLO definitions"))
	fmt.Println(tui.DimText.Render("  sre-toolkit slo list") + tui.Faint.Render("        — list configured SLOs"))
	fmt.Println(tui.DimText.Render("  sre-toolkit runbook list") + tui.Faint.Render("    — list available runbooks"))
	fmt.Print(tui.BrandingFooter())

	return nil
}

func prompt(reader *bufio.Reader, label, defaultVal string) string {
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

func generateConfig(project, team, prometheusURL, slackWebhook, awsRegion, awsProfile string) string {
	var b strings.Builder

	b.WriteString("# SRE Toolkit Configuration\n")
	b.WriteString("# Documentation: https://github.com/devopssrepractice/sre-toolkit\n\n")

	b.WriteString("project:\n")
	b.WriteString(fmt.Sprintf("  name: %s\n", project))
	b.WriteString(fmt.Sprintf("  team: %s\n", team))
	b.WriteString("\n")

	b.WriteString("# SLO definitions — loaded from slos/ directory\n")
	b.WriteString("slo:\n")
	b.WriteString("  definitions_dir: ./slos\n")
	b.WriteString("\n")

	b.WriteString("# Runbook definitions — loaded from runbooks/ directory\n")
	b.WriteString("runbook:\n")
	b.WriteString("  definitions_dir: ./runbooks\n")
	b.WriteString("  allow_shell: false  # Set to true to enable shell command execution\n")
	b.WriteString("\n")

	b.WriteString("integrations:\n")

	if prometheusURL != "" {
		b.WriteString("  prometheus:\n")
		b.WriteString(fmt.Sprintf("    url: %s\n", prometheusURL))
		b.WriteString("    timeout: 30s\n")
	} else {
		b.WriteString("  # prometheus:\n")
		b.WriteString("  #   url: http://prometheus:9090\n")
		b.WriteString("  #   timeout: 30s\n")
	}

	if slackWebhook != "" {
		b.WriteString("  slack:\n")
		b.WriteString(fmt.Sprintf("    webhook_url: %s\n", slackWebhook))
		b.WriteString("    default_channel: \"#sre-alerts\"\n")
	} else {
		b.WriteString("  # slack:\n")
		b.WriteString("  #   webhook_url: ${SLACK_WEBHOOK_URL}\n")
		b.WriteString("  #   default_channel: \"#sre-alerts\"\n")
	}

	b.WriteString("  # grafana:\n")
	b.WriteString("  #   url: http://grafana:3000\n")
	b.WriteString("  #   token: ${GRAFANA_TOKEN}  # Service account token\n")
	b.WriteString("\n")

	b.WriteString("cloud:\n")
	b.WriteString("  aws:\n")
	if awsRegion != "" {
		b.WriteString(fmt.Sprintf("    region: %s\n", awsRegion))
	} else {
		b.WriteString("    # region: us-east-1\n")
	}
	if awsProfile != "" {
		b.WriteString(fmt.Sprintf("    profile: %s\n", awsProfile))
	} else {
		b.WriteString("    # profile: default\n")
	}
	b.WriteString("\n")

	b.WriteString("storage:\n")
	b.WriteString("  type: file\n")
	b.WriteString("  path: ~/.sre-toolkit/data\n")
	b.WriteString("\n")

	b.WriteString("toil:\n")
	b.WriteString("  categories:\n")
	b.WriteString("    - deployment\n")
	b.WriteString("    - monitoring\n")
	b.WriteString("    - capacity\n")
	b.WriteString("    - access-management\n")
	b.WriteString("    - incident-response\n")
	b.WriteString("    - config-changes\n")
	b.WriteString("    - on-call\n")

	return b.String()
}
