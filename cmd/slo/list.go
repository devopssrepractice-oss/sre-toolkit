package slo

import (
	"fmt"
	"os"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	sloCalc "github.com/devopssrepractice/sre-toolkit/internal/slo"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/devopssrepractice/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configured SLOs",
	Example: `  sre-toolkit slo list
  sre-toolkit slo list -o json`,
	RunE: runList,
}

func runList(c *cobra.Command, args []string) error {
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
		fmt.Println(tui.StatusMuted.Render("  No SLO definitions found. Run 'sre-toolkit init' to get started."))
		return nil
	}

	fmt.Println(tui.SectionHeader("🎯", "SLO Definitions"))

	formatter := output.NewFormatter(cli.GetOutputFormat())

	td := &output.TableData{
		Headers: []string{"NAME", "SERVICE", "SLI TYPE", "TARGET", "WINDOW"},
		Rows:    make([][]string, len(definitions)),
	}

	for i, def := range definitions {
		td.Rows[i] = []string{
			def.Name,
			def.Service,
			string(def.SLI.Type),
			fmt.Sprintf("%.2f%%", def.Target),
			def.Window,
		}
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}
