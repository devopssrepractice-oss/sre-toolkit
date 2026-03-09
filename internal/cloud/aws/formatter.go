package aws

import (
	"fmt"

	"github.com/devopssrepractice/sre-toolkit/internal/tui"
)

// FormatUsage returns a styled usage percentage string.
func FormatUsage(pct float64) string {
	if pct < 0 {
		return tui.StatusMuted.Render("N/A")
	}

	text := fmt.Sprintf("%.1f%%", pct)
	switch {
	case pct >= 90:
		return tui.StatusDanger.Render(text)
	case pct >= 75:
		return tui.StatusWarning.Render(text)
	case pct >= 50:
		return tui.StatusInfo.Render(text)
	default:
		return tui.StatusHealthy.Render(text)
	}
}

// FormatValue returns a human-readable quota limit value.
func FormatValue(val float64) string {
	if val >= 1_000_000 {
		return fmt.Sprintf("%.1fM", val/1_000_000)
	}
	if val >= 1_000 {
		return fmt.Sprintf("%.1fK", val/1_000)
	}
	return fmt.Sprintf("%.0f", val)
}

// FormatUsageValue returns a human-readable usage value.
func FormatUsageValue(usage float64) string {
	if usage < 0 {
		return tui.StatusMuted.Render("N/A")
	}
	return FormatValue(usage)
}

// FormatAdjustable returns styled text indicating if a quota is adjustable.
func FormatAdjustable(adjustable bool) string {
	if adjustable {
		return tui.StatusHealthy.Render("Yes")
	}
	return tui.StatusMuted.Render("No")
}

// UsageBar returns a colored progress bar for quota usage.
func UsageBar(pct float64) string {
	if pct < 0 {
		return tui.StatusMuted.Render("────────────────────")
	}
	return tui.ProgressBar(pct, 20, "")
}

// FormatSource returns a styled label indicating how usage was obtained.
func FormatSource(source string) string {
	switch source {
	case "cloudwatch":
		return tui.StatusInfo.Render("CloudWatch")
	case "api":
		return tui.StatusHealthy.Render("API")
	default:
		return tui.StatusMuted.Render("—")
	}
}
