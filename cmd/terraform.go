package cmd

import (
	"fmt"
	"os"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	"github.com/devopssrepractice/sre-toolkit/internal/terraform"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
)

var (
	tfStatePath    string
	tfBackend      string
	tfResourceType string
)

var terraformCmd = &cobra.Command{
	Use:     "terraform",
	Aliases: []string{"tf"},
	Short:   "Terraform state analysis and drift detection",
	Long:    "Analyze Terraform state files, list managed resources, and detect configuration drift.",
}

var tfListCmd = &cobra.Command{
	Use:   "list",
	Short: "List resources in Terraform state",
	Example: `  sre-toolkit terraform list --state ./terraform.tfstate
  sre-toolkit tf list --state /path/to/project`,
	RunE: runTfList,
}

var tfSummaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Show summary of Terraform state",
	Example: `  sre-toolkit terraform summary --state ./terraform.tfstate
  sre-toolkit tf summary --state /path/to/project`,
	RunE: runTfSummary,
}

var tfFindCmd = &cobra.Command{
	Use:   "find [pattern]",
	Short: "Find resources matching a pattern",
	Args:  cobra.ExactArgs(1),
	Example: `  sre-toolkit terraform find aws_instance
  sre-toolkit tf find module.networking`,
	RunE: runTfFind,
}

func init() {
	terraformCmd.PersistentFlags().StringVar(&tfStatePath, "state", ".", "path to Terraform state file or directory")
	terraformCmd.PersistentFlags().StringVar(&tfBackend, "backend", "local", "state backend: local, s3")

	tfListCmd.Flags().StringVar(&tfResourceType, "type", "", "filter by resource type")

	terraformCmd.AddCommand(tfListCmd)
	terraformCmd.AddCommand(tfSummaryCmd)
	terraformCmd.AddCommand(tfFindCmd)
}

func runTfSummary(cmd *cobra.Command, args []string) error {
	mgr, err := terraform.NewStateManager(terraform.StateBackend(tfBackend), tfStatePath)
	if err != nil {
		return err
	}

	summary, err := mgr.ParseState()
	if err != nil {
		return err
	}

	formatter := output.NewFormatter(cli.GetOutputFormat())
	if cli.GetOutputFormat() != "table" {
		return formatter.Format(os.Stdout, summary)
	}

	fmt.Println(tui.SectionHeader("📋", "Terraform State Summary"))
	fmt.Printf("  Path:      %s\n", summary.Path)
	fmt.Printf("  Backend:   %s\n", summary.Backend)
	fmt.Printf("  Resources: %d\n\n", summary.ResourceCount)

	if len(summary.ProviderCounts) > 0 {
		fmt.Println(tui.SectionHeader("☁️", "Providers"))
		for provider, count := range summary.ProviderCounts {
			fmt.Printf("  %-20s %d resources\n", provider, count)
		}
		fmt.Println()
	}

	if len(summary.ModuleCounts) > 0 {
		fmt.Println(tui.SectionHeader("📦", "Modules"))
		for module, count := range summary.ModuleCounts {
			fmt.Printf("  %-30s %d resources\n", module, count)
		}
	}

	fmt.Print(tui.BrandingFooter())
	return nil
}

func runTfList(cmd *cobra.Command, args []string) error {
	mgr, err := terraform.NewStateManager(terraform.StateBackend(tfBackend), tfStatePath)
	if err != nil {
		return err
	}

	resources, err := mgr.ListResources()
	if err != nil {
		return err
	}

	if tfResourceType != "" {
		var filtered []terraform.Resource
		for _, r := range resources {
			if r.Type == tfResourceType {
				filtered = append(filtered, r)
			}
		}
		resources = filtered
	}

	formatter := output.NewFormatter(cli.GetOutputFormat())
	if cli.GetOutputFormat() != "table" {
		return formatter.Format(os.Stdout, resources)
	}

	fmt.Println(tui.SectionHeader("📋", fmt.Sprintf("Terraform Resources (%d)", len(resources))))
	for _, r := range resources {
		module := ""
		if r.Module != "" {
			module = fmt.Sprintf(" (%s)", r.Module)
		}
		fmt.Printf("  %-40s %-25s %s%s\n", r.Address, r.Type, r.Provider, module)
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

func runTfFind(cmd *cobra.Command, args []string) error {
	mgr, err := terraform.NewStateManager(terraform.StateBackend(tfBackend), tfStatePath)
	if err != nil {
		return err
	}

	matches, err := mgr.FindResource(args[0])
	if err != nil {
		return err
	}

	if len(matches) == 0 {
		fmt.Printf("No resources matching %q\n", args[0])
		return nil
	}

	formatter := output.NewFormatter(cli.GetOutputFormat())
	if cli.GetOutputFormat() != "table" {
		return formatter.Format(os.Stdout, matches)
	}

	fmt.Println(tui.SectionHeader("🔍", fmt.Sprintf("Found %d Resources", len(matches))))
	for _, r := range matches {
		module := ""
		if r.Module != "" {
			module = fmt.Sprintf(" (%s)", r.Module)
		}
		fmt.Printf("  %-40s %-25s %s%s\n", r.Address, r.Type, r.Provider, module)
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}
