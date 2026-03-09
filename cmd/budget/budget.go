package budget

import (
	"github.com/spf13/cobra"
)

// Cmd is the parent command for error budget operations.
var Cmd = &cobra.Command{
	Use:   "budget",
	Short: "Error Budget Reporter — automated SLO compliance reporting",
	Long:  "Generate error budget reports, check thresholds, and alert on budget consumption.",
}

func init() {
	Cmd.AddCommand(statusCmd)
	Cmd.AddCommand(reportCmd)
	Cmd.AddCommand(alertCmd)
}
