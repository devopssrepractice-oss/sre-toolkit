package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// ── Color Palette ────────────────────────────────────────────────────────────

var (
	// Primary brand colors
	Primary   = lipgloss.Color("#7C3AED") // Vivid purple
	Secondary = lipgloss.Color("#06B6D4") // Cyan
	Accent    = lipgloss.Color("#F59E0B") // Amber

	// Status colors
	Green  = lipgloss.Color("#10B981")
	Red    = lipgloss.Color("#EF4444")
	Yellow = lipgloss.Color("#F59E0B")
	Blue   = lipgloss.Color("#3B82F6")
	Gray   = lipgloss.Color("#6B7280")
	Muted  = lipgloss.Color("#9CA3AF")

	// Severity colors
	P1Color = lipgloss.Color("#EF4444") // Red
	P2Color = lipgloss.Color("#F97316") // Orange
	P3Color = lipgloss.Color("#F59E0B") // Amber
	P4Color = lipgloss.Color("#6B7280") // Gray
)

// ── Component Styles ─────────────────────────────────────────────────────────

// Banner renders the main CLI banner/header.
var Banner = lipgloss.NewStyle().
	Bold(true).
	Foreground(Primary).
	MarginBottom(1)

// Title renders section titles.
var Title = lipgloss.NewStyle().
	Bold(true).
	Foreground(Primary).
	PaddingLeft(1).
	BorderStyle(lipgloss.ThickBorder()).
	BorderLeft(true).
	BorderForeground(Primary)

// Subtitle renders smaller section headings.
var Subtitle = lipgloss.NewStyle().
	Bold(true).
	Foreground(Secondary)

// Description renders muted descriptive text.
var Description = lipgloss.NewStyle().
	Foreground(Muted).
	Italic(true)

// ── Status Badges ────────────────────────────────────────────────────────────

// StatusHealthy renders a green healthy indicator.
var StatusHealthy = lipgloss.NewStyle().
	Bold(true).
	Foreground(Green)

// StatusDanger renders a red danger indicator.
var StatusDanger = lipgloss.NewStyle().
	Bold(true).
	Foreground(Red)

// StatusWarning renders a yellow/amber warning indicator.
var StatusWarning = lipgloss.NewStyle().
	Bold(true).
	Foreground(Yellow)

// StatusInfo renders a blue info indicator.
var StatusInfo = lipgloss.NewStyle().
	Bold(true).
	Foreground(Blue)

// StatusMuted renders a gray/muted indicator.
var StatusMuted = lipgloss.NewStyle().
	Foreground(Gray)

// ── Severity Badges ──────────────────────────────────────────────────────────

func SeverityStyle(severity string) lipgloss.Style {
	base := lipgloss.NewStyle().Bold(true).Padding(0, 1)
	switch severity {
	case "P1":
		return base.Background(P1Color).Foreground(lipgloss.Color("#FFFFFF"))
	case "P2":
		return base.Background(P2Color).Foreground(lipgloss.Color("#FFFFFF"))
	case "P3":
		return base.Background(P3Color).Foreground(lipgloss.Color("#000000"))
	case "P4":
		return base.Background(P4Color).Foreground(lipgloss.Color("#FFFFFF"))
	default:
		return base.Background(Gray).Foreground(lipgloss.Color("#FFFFFF"))
	}
}

// ── Box / Panel Styles ───────────────────────────────────────────────────────

// InfoBox renders an informational panel.
var InfoBox = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(Secondary).
	Padding(1, 2).
	MarginTop(1).
	MarginBottom(1)

// SuccessBox renders a success panel.
var SuccessBox = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(Green).
	Padding(1, 2).
	MarginTop(1).
	MarginBottom(1)

// ErrorBox renders an error panel.
var ErrorBox = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(Red).
	Padding(1, 2).
	MarginTop(1).
	MarginBottom(1)

// WarningBox renders a warning panel.
var WarningBox = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(Yellow).
	Padding(1, 2).
	MarginTop(1).
	MarginBottom(1)

// ── Table Styles ─────────────────────────────────────────────────────────────

// TableHeader style for column headers.
var TableHeader = lipgloss.NewStyle().
	Bold(true).
	Foreground(Secondary).
	Padding(0, 2).
	BorderStyle(lipgloss.NormalBorder()).
	BorderBottom(true).
	BorderForeground(Gray)

// TableCell style for regular cells.
var TableCell = lipgloss.NewStyle().
	Padding(0, 2)

// TableCellHighlight for emphasized first column.
var TableCellHighlight = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("#FFFFFF")).
	Padding(0, 2)

// ── Key-Value Styles ─────────────────────────────────────────────────────────

// Key style for key-value display labels.
var Key = lipgloss.NewStyle().
	Bold(true).
	Foreground(Secondary).
	Width(20)

// Value style for key-value display values.
var Value = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#E5E7EB"))

// ── Miscellaneous ────────────────────────────────────────────────────────────

// Divider renders a horizontal separator.
var Divider = lipgloss.NewStyle().
	Foreground(Gray).
	MarginTop(1).
	MarginBottom(1)

// DimText for de-emphasized content.
var DimText = lipgloss.NewStyle().
	Foreground(Muted)

// Bold white text.
var BoldWhite = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("#FFFFFF"))

// Faint renders nearly invisible helper text.
var Faint = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#4B5563"))
