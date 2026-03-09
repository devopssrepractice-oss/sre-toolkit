package toil

import (
	"github.com/spf13/cobra"
)

// Cmd is the parent command for toil tracking operations.
var Cmd = &cobra.Command{
	Use:   "toil",
	Short: "Toil Tracker — measure and reduce operational toil",
	Long:  "Log, report, and analyze operational toil to identify automation opportunities.",
}

func init() {
	Cmd.AddCommand(logCmd)
	Cmd.AddCommand(reportCmd)
	Cmd.AddCommand(analyzeCmd)
	Cmd.AddCommand(categoriesCmd)
}
