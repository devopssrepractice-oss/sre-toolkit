package cloud

import (
	"github.com/spf13/cobra"
)

// Cmd is the parent command for cloud operations.
var Cmd = &cobra.Command{
	Use:   "cloud",
	Short: "Cloud FinOps — resource quotas, usage, and cost insights",
	Long:  "Check AWS resource quotas, usage percentages, and identify limits that need attention.",
}

func init() {
	Cmd.AddCommand(quotasCmd)
	Cmd.AddCommand(servicesCmd)
}
