package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Table renders a beautiful lipgloss-styled table.
type Table struct {
	Headers []string
	Rows    [][]string
}

// Render produces a styled string representation of the table.
func (t *Table) Render() string {
	if len(t.Headers) == 0 {
		return ""
	}

	// Calculate column widths
	widths := make([]int, len(t.Headers))
	for i, h := range t.Headers {
		widths[i] = len(h)
	}
	for _, row := range t.Rows {
		for i, cell := range row {
			if i < len(widths) && len(stripAnsi(cell)) > widths[i] {
				widths[i] = len(stripAnsi(cell))
			}
		}
	}

	// Add padding
	for i := range widths {
		widths[i] += 4
	}

	var b strings.Builder

	// Render header
	headerCells := make([]string, len(t.Headers))
	for i, h := range t.Headers {
		headerCells[i] = TableHeader.Width(widths[i]).Render(h)
	}
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, headerCells...))
	b.WriteString("\n")

	// Render rows
	for _, row := range t.Rows {
		cells := make([]string, len(t.Headers))
		for i := range t.Headers {
			val := ""
			if i < len(row) {
				val = row[i]
			}
			if i == 0 {
				cells[i] = TableCellHighlight.Width(widths[i]).Render(val)
			} else {
				cells[i] = TableCell.Width(widths[i]).Render(val)
			}
		}
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, cells...))
		b.WriteString("\n")
	}

	return b.String()
}

// ── Progress Bar ─────────────────────────────────────────────────────────────

// ProgressBar renders a visual progress bar with percentage.
func ProgressBar(percent float64, width int, label string) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	filled := int(percent / 100 * float64(width))
	empty := width - filled

	var barColor lipgloss.Color
	switch {
	case percent >= 80:
		barColor = Red
	case percent >= 50:
		barColor = Yellow
	default:
		barColor = Green
	}

	bar := lipgloss.NewStyle().Foreground(barColor).Render(strings.Repeat("█", filled)) +
		lipgloss.NewStyle().Foreground(Gray).Render(strings.Repeat("░", empty))

	pctStr := fmt.Sprintf("%5.1f%%", percent)
	pctStyle := lipgloss.NewStyle().Bold(true).Foreground(barColor)

	if label != "" {
		return fmt.Sprintf("  %s %s %s", lipgloss.NewStyle().Width(20).Render(label), bar, pctStyle.Render(pctStr))
	}
	return fmt.Sprintf("  %s %s", bar, pctStyle.Render(pctStr))
}

// ── Sparkline ────────────────────────────────────────────────────────────────

// Sparkline renders a mini inline chart from data points.
func Sparkline(data []float64) string {
	if len(data) == 0 {
		return ""
	}

	blocks := []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

	min, max := data[0], data[0]
	for _, v := range data {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	span := max - min
	if span == 0 {
		span = 1
	}

	var b strings.Builder
	for _, v := range data {
		idx := int((v - min) / span * 7)
		if idx > 7 {
			idx = 7
		}
		b.WriteString(blocks[idx])
	}

	return lipgloss.NewStyle().Foreground(Secondary).Render(b.String())
}

// ── Helper Icons ─────────────────────────────────────────────────────────────

func HealthIcon(healthy bool) string {
	if healthy {
		return StatusHealthy.Render("✓ Healthy")
	}
	return StatusDanger.Render("✗ Unhealthy")
}

func StatusIcon(status string) string {
	switch status {
	case "open":
		return StatusDanger.Render("● OPEN")
	case "investigating":
		return StatusWarning.Render("● INVESTIGATING")
	case "mitigated":
		return StatusInfo.Render("● MITIGATED")
	case "resolved":
		return StatusHealthy.Render("● RESOLVED")
	default:
		return StatusMuted.Render("● " + strings.ToUpper(status))
	}
}

func TrendIcon(trend string) string {
	switch trend {
	case "improving":
		return StatusHealthy.Render("↑ improving")
	case "degrading":
		return StatusDanger.Render("↓ degrading")
	default:
		return StatusMuted.Render("→ stable")
	}
}

func BurnRateSeverity(severity string) string {
	switch severity {
	case "critical":
		return StatusDanger.Render("● CRITICAL")
	case "warning":
		return StatusWarning.Render("● WARNING")
	default:
		return StatusHealthy.Render("● NORMAL")
	}
}

// ── ASCII Art Banner ─────────────────────────────────────────────────────────

// TopBanner renders the primary modern CLI banner with SanShivaSHELL branding
// at the top, like professional CLI tools (k9s, lazygit, terraform).
func TopBanner(version string) string {
	brandArt := []string{
		`░██████╗░█████╗░███╗░░██╗░██████╗██╗░░██╗██╗██╗░░░██╗░█████╗░░██████╗██╗░░██╗███████╗██╗░░░░░██╗░░░░░`,
		`██╔════╝██╔══██╗████╗░██║██╔════╝██║░░██║██║██║░░░██║██╔══██╗██╔════╝██║░░██║██╔════╝██║░░░░░██║░░░░░`,
		`╚█████╗░███████║██╔██╗██║╚█████╗░███████║██║╚██╗░██╔╝███████║╚█████╗░███████║█████╗░░██║░░░░░██║░░░░░`,
		`░╚═══██╗██╔══██║██║╚████║░╚═══██╗██╔══██║██║░╚████╔╝░██╔══██║░╚═══██╗██╔══██║██╔══╝░░██║░░░░░██║░░░░░`,
		`██████╔╝██║░░██║██║░╚███║██████╔╝██║░░██║██║░░╚██╔╝░░██║░░██║██████╔╝██║░░██║███████╗███████╗███████╗`,
		`╚═════╝░╚═╝░░╚═╝╚═╝░░╚══╝╚═════╝░╚═╝░░╚═╝╚═╝░░░╚═╝░░░╚═╝░░╚═╝╚═════╝░╚═╝░░╚═╝╚══════╝╚══════╝╚══════╝`,
	}

	// Brand colors: SanShiva gradient (emerald-400 → cyan → purple), SHELL emerald-500
	sanStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#34d399")).Bold(true)    // emerald-light — gradient start
	shiStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#22d3ee")).Bold(true)    // cyan — gradient middle
	vaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#a855f7")).Bold(true)     // purple — gradient end
	shellStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#10b981")).Bold(true)  // emerald primary — SHELL
	borderStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#10b981"))            // emerald primary
	promptStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#10b981")).Bold(true) // emerald primary
	urlStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#22d3ee"))               // cyan
	dimStyle := lipgloss.NewStyle().Foreground(Muted)                                  // muted gray for text
	tagStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#10b981")).Bold(true)    // emerald primary

	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(borderStyle.Render("  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━") + "\n")
	for _, line := range brandArt {
		runes := []rune(line)
		sanPart := string(runes[0:25])   // S-A-N
		shiPart := string(runes[25:44])  // S-H-I
		vaPart := string(runes[44:61])   // V-A
		shellPart := string(runes[61:])  // S-H-E-L-L
		b.WriteString(sanStyle.Render(sanPart) + shiStyle.Render(shiPart) + vaStyle.Render(vaPart) + shellStyle.Render(shellPart) + "\n")
	}
	b.WriteString(borderStyle.Render("  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━") + "\n")
	b.WriteString("  " + promptStyle.Render(">_") + " " + urlStyle.Render("https://sanshivashell.app"))
	b.WriteString(dimStyle.Render("  ·  "))
	b.WriteString(tagStyle.Render("SRE Toolkit"))
	if strings.HasPrefix(version, "v") {
		b.WriteString(dimStyle.Render(" "+version))
	} else {
		b.WriteString(dimStyle.Render(" v"+version))
	}
	b.WriteString(dimStyle.Render("  ·  Open Source Reliability Tools") + "\n")

	return b.String()
}

// RenderBanner renders a version-stamped banner (alias for TopBanner).
func RenderBanner(version string) string {
	return TopBanner(version)
}

// BrandingFooter renders a compact "Powered by SanShivaSHELL" footer for command output.
func BrandingFooter() string {
	powered := lipgloss.NewStyle().Foreground(Gray).Render("  Powered by ")
	san := lipgloss.NewStyle().Foreground(lipgloss.Color("#34d399")).Bold(true).Render("San")
	shi := lipgloss.NewStyle().Foreground(lipgloss.Color("#22d3ee")).Bold(true).Render("Shi")
	va := lipgloss.NewStyle().Foreground(lipgloss.Color("#a855f7")).Bold(true).Render("va")
	shell := lipgloss.NewStyle().Foreground(lipgloss.Color("#10b981")).Bold(true).Render("SHELL")
	sep := lipgloss.NewStyle().Foreground(Gray).Render(" · ")
	url := lipgloss.NewStyle().Foreground(lipgloss.Color("#22d3ee")).Render("https://sanshivashell.app")
	return fmt.Sprintf("\n%s%s%s%s%s%s%s\n", powered, san, shi, va, shell, sep, url)
}

// ── Key-Value Pair ───────────────────────────────────────────────────────────

func KeyValue(key, value string) string {
	return Key.Render(key) + Value.Render(value)
}

// ── Section Header ───────────────────────────────────────────────────────────

func SectionHeader(icon, title string) string {
	return "\n" + Title.Render(icon+" "+title) + "\n"
}

// ── Validation Results ───────────────────────────────────────────────────────

func ValidationPass(name, detail string) string {
	return StatusHealthy.Render("  ✓ ") + BoldWhite.Render(name) + DimText.Render("  "+detail)
}

func ValidationFail(name string, errors []string) string {
	var b strings.Builder
	b.WriteString(StatusDanger.Render("  ✗ ") + BoldWhite.Render(name) + StatusDanger.Render(fmt.Sprintf("  — %d error(s)", len(errors))))
	for _, e := range errors {
		b.WriteString("\n" + DimText.Render("      • "+e))
	}
	return b.String()
}

// ValidationSkip renders a skipped validation item.
func ValidationSkip(name, reason string) string {
	return StatusMuted.Render("  — ") + BoldWhite.Render(name) + DimText.Render("  "+reason)
}

// ── Timeline Entry ───────────────────────────────────────────────────────────

func TimelineEntry(icon, timestamp, description, author string) string {
	return fmt.Sprintf("  %s  %s  %s  %s",
		icon,
		lipgloss.NewStyle().Foreground(Secondary).Render(timestamp),
		description,
		Faint.Render("— "+author),
	)
}

// stripAnsi is a basic helper (for width calculation we only handle our formatted strings).
func stripAnsi(s string) string {
	// Simplified: just return original length for non-ANSI strings
	// In practice, the lipgloss rendering handles widths correctly
	return s
}
