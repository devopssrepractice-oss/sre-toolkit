package output

import (
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── TUI-aligned color palette ────────────────────────────────────────────────
var (
	tblPrimary   = lipgloss.Color("#7C3AED") // Vivid purple
	tblSecondary = lipgloss.Color("#06B6D4") // Cyan
	tblGreen     = lipgloss.Color("#10B981")
	tblRed       = lipgloss.Color("#EF4444")
	tblOrange    = lipgloss.Color("#F97316")
	tblYellow    = lipgloss.Color("#F59E0B")
	tblBlue      = lipgloss.Color("#3B82F6")
	tblGray      = lipgloss.Color("#6B7280")
	tblWhite     = lipgloss.Color("#FFFFFF")
)

// Lipgloss styles for table rendering — aligned with internal/tui theme.
var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(tblSecondary).
			Padding(0, 2)
	cellStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D1D5DB")).
			Padding(0, 2)
	firstColStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(tblWhite).
			Padding(0, 2)
	separatorStyle = lipgloss.NewStyle().
			Foreground(tblPrimary)
	rowAltStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E5E7EB")).
			Padding(0, 2)
)

// ── Semantic cell stylers ────────────────────────────────────────────────────

// styleSeverity colors P1–P4 severity badges.
func styleSeverity(val string) string {
	base := lipgloss.NewStyle().Bold(true).Padding(0, 1)
	switch val {
	case "P1":
		return base.Background(tblRed).Foreground(tblWhite).Render(val)
	case "P2":
		return base.Background(tblOrange).Foreground(tblWhite).Render(val)
	case "P3":
		return base.Background(tblYellow).Foreground(lipgloss.Color("#000000")).Render(val)
	case "P4":
		return base.Background(tblGray).Foreground(tblWhite).Render(val)
	default:
		return val
	}
}

// styleStatus colors incident/SLO statuses.
func styleStatus(val string) string {
	s := lipgloss.NewStyle().Bold(true)
	switch strings.ToLower(val) {
	case "open":
		return s.Foreground(tblRed).Render("● " + val)
	case "investigating":
		return s.Foreground(tblYellow).Render("● " + val)
	case "mitigated":
		return s.Foreground(tblBlue).Render("● " + val)
	case "resolved":
		return s.Foreground(tblGreen).Render("● " + val)
	default:
		return val
	}
}

// styleHealth colors health/status indicators.
func styleHealth(val string) string {
	lower := strings.ToLower(val)
	if strings.Contains(lower, "healthy") || strings.Contains(lower, "✓") {
		return lipgloss.NewStyle().Bold(true).Foreground(tblGreen).Render(val)
	}
	if strings.Contains(lower, "unhealthy") || strings.Contains(lower, "✗") {
		return lipgloss.NewStyle().Bold(true).Foreground(tblRed).Render(val)
	}
	return val
}

// stylePercentage colors budget/usage percentages.
func stylePercentage(val string) string {
	// Only style if it looks like a percentage
	if !strings.HasSuffix(val, "%") {
		return val
	}
	return lipgloss.NewStyle().Foreground(tblSecondary).Bold(true).Render(val)
}

// styleBurnRate colors burn rate severity indicators.
func styleBurnSeverity(val string) string {
	lower := strings.ToLower(val)
	if strings.Contains(lower, "critical") {
		return lipgloss.NewStyle().Bold(true).Foreground(tblRed).Render(val)
	}
	if strings.Contains(lower, "warning") {
		return lipgloss.NewStyle().Bold(true).Foreground(tblYellow).Render(val)
	}
	if strings.Contains(lower, "normal") {
		return lipgloss.NewStyle().Bold(true).Foreground(tblGreen).Render(val)
	}
	return val
}

// semanticColumnStylers maps header names to value-styling functions.
var semanticColumnStylers = map[string]func(string) string{
	"SEVERITY":    styleSeverity,
	"STATUS":      styleStatus,
	"HEALTH":      styleHealth,
	"BUDGET LEFT": stylePercentage,
	"USAGE %":     stylePercentage,
	"CURRENT":     stylePercentage,
	"TARGET":      stylePercentage,
	"BURN RATE":   stylePercentage,
}

// TableFormatter outputs data as a formatted terminal table.
type TableFormatter struct{}

func (f *TableFormatter) Format(w io.Writer, data interface{}) error {
	// Handle TableData for explicit table formatting
	if td, ok := data.(*TableData); ok {
		return renderTable(w, td.Headers, td.Rows)
	}

	// Handle slices as auto-table
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Slice {
		if v.Len() == 0 {
			muted := lipgloss.NewStyle().Foreground(tblGray)
			fmt.Fprintln(w, muted.Render("  No results found."))
			return nil
		}
		headers, rows := reflectToTable(v)
		return renderTable(w, headers, rows)
	}

	// Single object: key-value pairs
	fmt.Fprintf(w, "%+v\n", data)
	return nil
}

// TableData allows explicit control over table content.
type TableData struct {
	Headers []string
	Rows    [][]string
}

func renderTable(w io.Writer, headers []string, rows [][]string) error {
	if len(headers) == 0 {
		return nil
	}

	// Build a header→index map for semantic styling
	headerIdx := make(map[int]func(string) string)
	for i, h := range headers {
		upper := strings.ToUpper(h)
		if styler, ok := semanticColumnStylers[upper]; ok {
			headerIdx[i] = styler
		}
		// Also match last column if header contains STATUS or SEVERITY
		if strings.Contains(upper, "SEVERITY") {
			headerIdx[i] = styleSeverity
		}
		if strings.Contains(upper, "STATUS") && headerIdx[i] == nil {
			headerIdx[i] = styleStatus
		}
	}

	// Calculate column widths (using raw text, not styled width)
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Add padding
	for i := range widths {
		widths[i] += 4
	}

	// Render header row
	headerCells := make([]string, len(headers))
	for i, h := range headers {
		headerCells[i] = headerStyle.Width(widths[i]).Render(h)
	}
	fmt.Fprintln(w, lipgloss.JoinHorizontal(lipgloss.Top, headerCells...))

	// Separator — purple themed
	totalWidth := 0
	for _, w := range widths {
		totalWidth += w
	}
	fmt.Fprintln(w, separatorStyle.Render(strings.Repeat("━", totalWidth)))

	// Render data rows with alternating subtle shading
	for rowIdx, row := range rows {
		cells := make([]string, len(headers))
		for i := range headers {
			val := ""
			if i < len(row) {
				val = row[i]
			}

			// Apply semantic styling if this column has a styler
			if styler, ok := headerIdx[i]; ok {
				styledVal := styler(val)
				cells[i] = lipgloss.NewStyle().Width(widths[i]).Padding(0, 2).Render(styledVal)
				continue
			}

			if i == 0 {
				cells[i] = firstColStyle.Width(widths[i]).Render(val)
			} else if rowIdx%2 == 1 {
				cells[i] = rowAltStyle.Width(widths[i]).Render(val)
			} else {
				cells[i] = cellStyle.Width(widths[i]).Render(val)
			}
		}
		fmt.Fprintln(w, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	}

	return nil
}

func reflectToTable(v reflect.Value) ([]string, [][]string) {
	if v.Len() == 0 {
		return nil, nil
	}

	elemType := v.Type().Elem()
	if elemType.Kind() == reflect.Ptr {
		elemType = elemType.Elem()
	}

	var headers []string
	for i := 0; i < elemType.NumField(); i++ {
		field := elemType.Field(i)
		name := field.Tag.Get("json")
		if name == "" || name == "-" {
			name = field.Name
		}
		name = strings.Split(name, ",")[0]
		headers = append(headers, strings.ToUpper(name))
	}

	var rows [][]string
	for i := 0; i < v.Len(); i++ {
		elem := v.Index(i)
		if elem.Kind() == reflect.Ptr {
			elem = elem.Elem()
		}
		var row []string
		for j := 0; j < elem.NumField(); j++ {
			row = append(row, fmt.Sprintf("%v", elem.Field(j).Interface()))
		}
		rows = append(rows, row)
	}

	return headers, rows
}
