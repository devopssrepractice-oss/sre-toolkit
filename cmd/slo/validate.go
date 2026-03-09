package slo

import (
	"fmt"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	sloCalc "github.com/devopssrepractice/sre-toolkit/internal/slo"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate SLO definitions",
	Long:  "Check all SLO YAML files for errors and best practices.",
	Example: `  sre-toolkit slo validate
  sre-toolkit slo validate ./custom-slos/`,
	RunE: runValidate,
}

func runValidate(c *cobra.Command, args []string) error {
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
		fmt.Println(tui.StatusMuted.Render("  No SLO definitions found."))
		return nil
	}

	fmt.Println(tui.SectionHeader("✅", "SLO Validation"))

	hasErrors := false
	for _, def := range definitions {
		errors := sloCalc.ValidateDefinition(def)

		if len(errors) == 0 {
			fmt.Println(tui.ValidationPass(def.Name, fmt.Sprintf("(%s)", def.Service)))
		} else {
			hasErrors = true
			fmt.Println(tui.ValidationFail(fmt.Sprintf("%s (%s)", def.Name, def.Service), errors))
		}
	}

	fmt.Println()
	if hasErrors {
		return fmt.Errorf("validation failed")
	}
	fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("All %d SLO definitions are valid.", len(definitions))))
	fmt.Print(tui.BrandingFooter())
	return nil
}
