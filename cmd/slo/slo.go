package slo

import (
	"github.com/spf13/cobra"
)

// Cmd is the parent command for SLO operations.
var Cmd = &cobra.Command{
	Use:   "slo",
	Short: "SLO Calculator — define and track Service Level Objectives",
	Long:  "Tools for defining, validating, and calculating SLO metrics including error budgets and burn rates.",
}

func init() {
	Cmd.AddCommand(calculateCmd)
	Cmd.AddCommand(burnRateCmd)
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(validateCmd)
	Cmd.AddCommand(generateRulesCmd)
}
