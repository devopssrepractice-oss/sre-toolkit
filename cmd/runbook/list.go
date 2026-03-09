package runbook

import (
	"fmt"
	"os"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	rbEngine "github.com/devopssrepractice/sre-toolkit/internal/runbook"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/devopssrepractice/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available runbooks",
	Example: `  sre-toolkit runbook list
  sre-toolkit runbook list -o json`,
	RunE: runList,
}

func runList(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermRunbookRead); err != nil {
		return err
	}

	defsDir := viper.GetString("runbook.definitions_dir")
	if defsDir == "" {
		defsDir = "./runbooks"
	}

	runbooks, err := rbEngine.ListRunbooks(defsDir)
	if err != nil {
		return fmt.Errorf("listing runbooks: %w", err)
	}

	if len(runbooks) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No runbooks found. Run 'sre-toolkit init' to create examples."))
		return nil
	}

	fmt.Println(tui.SectionHeader("📖", "Available Runbooks"))

	formatter := output.NewFormatter(cli.GetOutputFormat())

	td := &output.TableData{
		Headers: []string{"NAME", "DESCRIPTION", "STEPS", "PARAMS"},
		Rows:    make([][]string, len(runbooks)),
	}

	for i, rb := range runbooks {
		var paramNames string
		for j, p := range rb.Params {
			if j > 0 {
				paramNames += ", "
			}
			paramNames += p.Name
		}
		if paramNames == "" {
			paramNames = "-"
		}

		td.Rows[i] = []string{
			rb.Name,
			rb.Description,
			fmt.Sprintf("%d", len(rb.Steps)),
			paramNames,
		}
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}
