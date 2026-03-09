package runbook

import (
	"github.com/spf13/cobra"
)

// Cmd is the parent command for runbook operations.
var Cmd = &cobra.Command{
	Use:   "runbook",
	Short: "Runbook Engine — automated runbook execution with approval gates",
	Long:  "Execute, validate, and manage operational runbooks with step-by-step progression and rollback support.",
}

func init() {
	Cmd.AddCommand(runCmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(validateCmd)
}
