package incident

import (
	"github.com/spf13/cobra"
)

// Cmd is the parent command for incident operations.
var Cmd = &cobra.Command{
	Use:   "incident",
	Short: "Incident Commander — structured incident management workflow",
	Long:  "Create, manage, and review incidents with timeline tracking and postmortem generation.",
}

func init() {
	Cmd.AddCommand(createCmd)
	Cmd.AddCommand(updateCmd)
	Cmd.AddCommand(resolveCmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(timelineCmd)
	Cmd.AddCommand(postmortemCmd)
	Cmd.AddCommand(escalateCmd)
}
