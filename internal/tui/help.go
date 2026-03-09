package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

// ── Help Template Styles ─────────────────────────────────────────────────────

var (
	helpHeading = lipgloss.NewStyle().
			Bold(true).
			Foreground(Primary).
			MarginTop(1)

	helpCommand = lipgloss.NewStyle().
			Foreground(Secondary).
			Bold(true)

	helpFlag = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#10B981"))

	helpFlagDesc = lipgloss.NewStyle().
			Foreground(Muted)

	helpExample = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A78BFA")).
			MarginLeft(2)

	helpAlias = lipgloss.NewStyle().
			Foreground(Gray).
			Italic(true)
)

// ApplyCustomHelp sets styled help and usage functions on the root command.
// All child commands inherit these automatically.
func ApplyCustomHelp(cmd *cobra.Command) {
	cmd.SetHelpFunc(styledHelpFunc)
	cmd.SetUsageFunc(styledUsageFunc)
}

func styledHelpFunc(cmd *cobra.Command, args []string) {
	fmt.Fprint(cmd.OutOrStdout(), renderHelp(cmd))
}

func styledUsageFunc(cmd *cobra.Command) error {
	fmt.Fprint(cmd.OutOrStdout(), renderUsage(cmd))
	return nil
}

// ── Render Help ──────────────────────────────────────────────────────────────

func renderHelp(cmd *cobra.Command) string {
	var b strings.Builder

	// Header
	name := helpCommand.Render(cmd.CommandPath())
	if cmd.Short != "" {
		b.WriteString(name + " — " + cmd.Short + "\n")
	} else {
		b.WriteString(name + "\n")
	}

	// Long description — if it already contains ANSI escapes (e.g. TopBanner),
	// render as-is to preserve embedded colors; otherwise apply subtle gray.
	if cmd.Long != "" {
		if strings.Contains(cmd.Long, "\x1b[") {
			b.WriteString("\n" + cmd.Long + "\n")
		} else {
			b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#E5E7EB")).Render(cmd.Long) + "\n")
		}
	}

	// Usage
	b.WriteString("\n" + helpHeading.Render("USAGE") + "\n")
	if cmd.Runnable() {
		b.WriteString("  " + helpCommand.Render(cmd.UseLine()) + "\n")
	}
	if cmd.HasAvailableSubCommands() {
		b.WriteString("  " + helpCommand.Render(cmd.CommandPath()+" [command]") + "\n")
	}

	// Examples
	if cmd.HasExample() {
		b.WriteString("\n" + helpHeading.Render("EXAMPLES") + "\n")
		for _, line := range strings.Split(cmd.Example, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			b.WriteString(helpExample.Render(line) + "\n")
		}
	}

	// Available commands
	if cmd.HasAvailableSubCommands() {
		b.WriteString("\n" + helpHeading.Render("COMMANDS") + "\n")
		maxLen := 0
		for _, sub := range cmd.Commands() {
			if !sub.IsAvailableCommand() {
				continue
			}
			if len(sub.Name()) > maxLen {
				maxLen = len(sub.Name())
			}
		}
		for _, sub := range cmd.Commands() {
			if !sub.IsAvailableCommand() {
				continue
			}
			padding := strings.Repeat(" ", maxLen-len(sub.Name())+2)
			b.WriteString("  " + helpCommand.Render(sub.Name()) + padding + helpFlagDesc.Render(sub.Short) + "\n")
		}
	}

	// Flags
	if cmd.HasAvailableLocalFlags() {
		b.WriteString("\n" + helpHeading.Render("FLAGS") + "\n")
		b.WriteString(colorizeFlags(cmd.LocalFlags().FlagUsages()))
	}

	// Inherited / Persistent flags
	if cmd.HasAvailableInheritedFlags() {
		b.WriteString("\n" + helpHeading.Render("GLOBAL FLAGS") + "\n")
		b.WriteString(colorizeFlags(cmd.InheritedFlags().FlagUsages()))
	}

	// Aliases
	if len(cmd.Aliases) > 0 {
		b.WriteString("\n" + helpHeading.Render("ALIASES") + "\n")
		b.WriteString("  " + helpAlias.Render(strings.Join(cmd.Aliases, ", ")) + "\n")
	}

	// Footer
	if cmd.HasAvailableSubCommands() {
		b.WriteString("\n" + DimText.Render("Use \""+cmd.CommandPath()+" [command] --help\" for more information about a command.") + "\n")
	}

	b.WriteString(BrandingFooter())
	return b.String()
}

// ── Render Usage (shorter, shown on error) ───────────────────────────────────

func renderUsage(cmd *cobra.Command) string {
	var b strings.Builder

	b.WriteString(helpHeading.Render("USAGE") + "\n")
	if cmd.Runnable() {
		b.WriteString("  " + helpCommand.Render(cmd.UseLine()) + "\n")
	}
	if cmd.HasAvailableSubCommands() {
		b.WriteString("  " + helpCommand.Render(cmd.CommandPath()+" [command]") + "\n")
	}

	if cmd.HasAvailableSubCommands() {
		b.WriteString("\n" + helpHeading.Render("COMMANDS") + "\n")
		maxLen := 0
		for _, sub := range cmd.Commands() {
			if !sub.IsAvailableCommand() {
				continue
			}
			if len(sub.Name()) > maxLen {
				maxLen = len(sub.Name())
			}
		}
		for _, sub := range cmd.Commands() {
			if !sub.IsAvailableCommand() {
				continue
			}
			padding := strings.Repeat(" ", maxLen-len(sub.Name())+2)
			b.WriteString("  " + helpCommand.Render(sub.Name()) + padding + helpFlagDesc.Render(sub.Short) + "\n")
		}
	}

	if cmd.HasAvailableLocalFlags() {
		b.WriteString("\n" + helpHeading.Render("FLAGS") + "\n")
		b.WriteString(colorizeFlags(cmd.LocalFlags().FlagUsages()))
	}

	if cmd.HasAvailableInheritedFlags() {
		b.WriteString("\n" + helpHeading.Render("GLOBAL FLAGS") + "\n")
		b.WriteString(colorizeFlags(cmd.InheritedFlags().FlagUsages()))
	}

	if cmd.HasAvailableSubCommands() {
		b.WriteString("\n" + DimText.Render("Use \""+cmd.CommandPath()+" [command] --help\" for more information about a command.") + "\n")
	}

	b.WriteString("\n")
	return b.String()
}

// ── Helpers ──────────────────────────────────────────────────────────────────

func colorizeFlags(raw string) string {
	var out strings.Builder
	for _, line := range strings.Split(raw, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		// Cobra flag lines look like "  --flag type   description"
		// Colorize the --flag part green and the rest dim
		trimmed := strings.TrimLeft(line, " ")
		indent := line[:len(line)-len(trimmed)]

		parts := strings.SplitN(trimmed, "   ", 2)
		if len(parts) == 2 {
			out.WriteString(indent + helpFlag.Render(parts[0]) + "   " + helpFlagDesc.Render(strings.TrimSpace(parts[1])) + "\n")
		} else {
			// Single long line — just color the flags portion
			out.WriteString(indent + helpFlag.Render(trimmed) + "\n")
		}
	}
	return out.String()
}
