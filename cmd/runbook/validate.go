package runbook

import (
	"fmt"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	rbEngine "github.com/devopssrepractice/sre-toolkit/internal/runbook"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var validateCmd = &cobra.Command{
	Use:   "validate [file]",
	Short: "Validate runbook definitions",
	Long:  "Check runbook YAML files for errors.",
	Example: `  sre-toolkit runbook validate
  sre-toolkit runbook validate ./runbooks/restart-service.yaml`,
	RunE: runValidate,
}

func runValidate(c *cobra.Command, args []string) error {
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
		fmt.Println(tui.StatusMuted.Render("  No runbooks found."))
		return nil
	}

	hasErrors := false
	for _, rb := range runbooks {
		errors := rbEngine.ValidateRunbook(&rb)

		if len(errors) == 0 {
			fmt.Println(tui.ValidationPass(rb.Name, fmt.Sprintf("%d steps", len(rb.Steps))))
		} else {
			hasErrors = true
			fmt.Println(tui.ValidationFail(rb.Name, errors))
		}
	}

	fmt.Println()
	if hasErrors {
		return fmt.Errorf("validation failed")
	}
	fmt.Println(tui.StatusHealthy.Render("All runbooks are valid."))
	return nil
}
