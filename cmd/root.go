package cmd

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/devopssrepractice/sre-toolkit/cmd/budget"
	"github.com/devopssrepractice/sre-toolkit/cmd/cloud"
	"github.com/devopssrepractice/sre-toolkit/cmd/incident"
	"github.com/devopssrepractice/sre-toolkit/cmd/runbook"
	"github.com/devopssrepractice/sre-toolkit/cmd/slo"
	"github.com/devopssrepractice/sre-toolkit/cmd/toil"
	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	"github.com/devopssrepractice/sre-toolkit/internal/rbac"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile    string
	outputFmt  string
	verbose    bool
	logFormat  string
	actor      string
)

var rootCmd = &cobra.Command{
	Use:   "sre-toolkit",
	Short: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7C3AED")).Render("SRE Toolkit") + " — Open Source Reliability Tools | " +
		lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Render("SanShivaSHELL"),
	Long: tui.TopBanner(Version) + `
` + lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7C3AED")).Render("Available tools:") + `
` + lipgloss.NewStyle().Foreground(lipgloss.Color("#06B6D4")).Render("  slo") + `       — Define and track Service Level Objectives
` + lipgloss.NewStyle().Foreground(lipgloss.Color("#06B6D4")).Render("  budget") + `    — Automated SLO compliance & error budget reporting
` + lipgloss.NewStyle().Foreground(lipgloss.Color("#06B6D4")).Render("  runbook") + `   — Automated runbook execution with approval gates
` + lipgloss.NewStyle().Foreground(lipgloss.Color("#06B6D4")).Render("  incident") + `  — Structured incident management workflow
` + lipgloss.NewStyle().Foreground(lipgloss.Color("#06B6D4")).Render("  toil") + `      — Measure and reduce operational toil
` + lipgloss.NewStyle().Foreground(lipgloss.Color("#06B6D4")).Render("  cloud") + `     — Multi-cloud FinOps: AWS, Azure, GCP, Kubernetes quotas
` + lipgloss.NewStyle().Foreground(lipgloss.Color("#06B6D4")).Render("  terraform") + ` — Terraform state analysis and resource inventory

` + lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF")).Render("Get started:") + `
  sre-toolkit init                              Initialize a new project
  sre-toolkit slo burn-rate --service api       Calculate error budget burn rate
  sre-toolkit incident create --severity P1     Create a new incident`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	tui.ApplyCustomHelp(rootCmd)
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default .sre-toolkit.yaml)")
	rootCmd.PersistentFlags().StringVarP(&outputFmt, "output", "o", "table", "output format: table, json, yaml")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVar(&logFormat, "log-format", "text", "log format: text, json")
	rootCmd.PersistentFlags().StringVar(&actor, "actor", "", "actor identity for RBAC (overrides SRE_TOOLKIT_ACTOR env)")

	// Register sub-commands
	rootCmd.AddCommand(slo.Cmd)
	rootCmd.AddCommand(budget.Cmd)
	rootCmd.AddCommand(cloud.Cmd)
	rootCmd.AddCommand(runbook.Cmd)
	rootCmd.AddCommand(incident.Cmd)
	rootCmd.AddCommand(toil.Cmd)
	rootCmd.AddCommand(integrationsCmd)
	rootCmd.AddCommand(oncallCmd)
	rootCmd.AddCommand(metricsCmd)
	rootCmd.AddCommand(terraformCmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName(".sre-toolkit")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")

		home, err := os.UserHomeDir()
		if err == nil {
			viper.AddConfigPath(home + "/.sre-toolkit")
		}
	}

	viper.SetEnvPrefix("SRE_TOOLKIT")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			tui.Logger.Debug("Using config file", "path", viper.ConfigFileUsed())
		}
	}

	// Sync local flags to shared cli package so sub-commands can access them.
	cli.SetOutputFormat(outputFmt)
	cli.SetVerbose(verbose)
	cli.SetLogFormat(logFormat)
	tui.SetVerbose(verbose)

	// Initialize RBAC enforcer
	initRBAC()
}

func initRBAC() {
	rbacEnabled := viper.GetBool("rbac.enabled")

	// Convert config roles to model roles
	var configRoles []models.Role
	var rawRoles []struct {
		Name        string   `mapstructure:"name"`
		Permissions []string `mapstructure:"permissions"`
	}
	if err := viper.UnmarshalKey("rbac.roles", &rawRoles); err == nil {
		for _, r := range rawRoles {
			configRoles = append(configRoles, models.Role{Name: r.Name, Permissions: r.Permissions})
		}
	}

	enforcer := rbac.NewEnforcer(rbacEnabled, configRoles)

	// Load actor-role assignments from config
	assignments := viper.GetStringMapString("rbac.assignments")
	for actorName, roleName := range assignments {
		if err := enforcer.AssignRole(actorName, roleName); err != nil {
			if verbose {
				tui.Logger.Warn("RBAC assignment failed", "actor", actorName, "role", roleName, "err", err)
			}
		}
	}

	// Resolve actor: flag > env var
	actorIdentity := actor
	if actorIdentity == "" {
		actorIdentity = os.Getenv("SRE_TOOLKIT_ACTOR")
	}

	cli.SetEnforcer(enforcer)
	cli.SetActor(actorIdentity)
}
