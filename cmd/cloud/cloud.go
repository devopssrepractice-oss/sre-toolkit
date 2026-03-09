package cloud

import (
	"github.com/spf13/cobra"
)

// Cmd is the parent command for cloud operations.
var Cmd = &cobra.Command{
	Use:   "cloud",
	Short: "Multi-Cloud FinOps — resource quotas, usage, and cost insights",
	Long:  "Check resource quotas and usage across AWS, Azure, GCP, and Kubernetes clusters.",
}

func init() {
	Cmd.AddCommand(quotasCmd)
	Cmd.AddCommand(servicesCmd)
}
