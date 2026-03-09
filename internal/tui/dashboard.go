package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── SLO Dashboard Model ─────────────────────────────────────────────────────

// SLORow represents a single SLO entry for the dashboard.
type SLORow struct {
	Service   string
	Name      string
	Current   float64
	Target    float64
	BudgetPct float64 // budget remaining %
	BurnRate  float64
	Healthy   bool
}

// DashboardModel is the bubbletea model for the interactive SLO dashboard.
type DashboardModel struct {
	rows     []SLORow
	cursor   int
	spinner  spinner.Model
	width    int
	height   int
	quitting bool
}

type dashKeyMap struct {
	Up   key.Binding
	Down key.Binding
	Quit key.Binding
}

var dashKeys = dashKeyMap{
	Up:   key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down: key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Quit: key.NewBinding(key.WithKeys("q", "ctrl+c", "esc"), key.WithHelp("q", "quit")),
}

// NewDashboard creates a new SLO dashboard model.
func NewDashboard(rows []SLORow) DashboardModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(Primary)

	return DashboardModel{
		rows:    rows,
		spinner: s,
	}
}

func (m DashboardModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m DashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, dashKeys.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, dashKeys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, dashKeys.Down):
			if m.cursor < len(m.rows)-1 {
				m.cursor++
			}
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m DashboardModel) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Header
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(Primary).
		MarginBottom(1).
		Render("  📊 SRE Toolkit — SLO Dashboard " + m.spinner.View())
	b.WriteString(header + "\n\n")

	// Column headers
	headerLine := lipgloss.NewStyle().
		Foreground(Secondary).
		Bold(true).
		Render(fmt.Sprintf("  %-20s %-25s %10s %10s %12s %10s %10s",
			"SERVICE", "SLO", "CURRENT", "TARGET", "BUDGET LEFT", "BURN RATE", "STATUS"))
	b.WriteString(headerLine + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(Gray).Render("  "+strings.Repeat("─", 100)) + "\n")

	// Rows
	for i, row := range m.rows {
		cursor := "  "
		style := lipgloss.NewStyle()
		if i == m.cursor {
			cursor = lipgloss.NewStyle().Foreground(Primary).Bold(true).Render("▸ ")
			style = style.Bold(true)
		}

		statusStr := StatusHealthy.Render("✓")
		if !row.Healthy {
			statusStr = StatusDanger.Render("✗")
		}

		budgetStr := fmt.Sprintf("%.1f%%", row.BudgetPct)
		budgetStyle := lipgloss.NewStyle()
		switch {
		case row.BudgetPct < 20:
			budgetStyle = budgetStyle.Foreground(Red)
		case row.BudgetPct < 50:
			budgetStyle = budgetStyle.Foreground(Yellow)
		default:
			budgetStyle = budgetStyle.Foreground(Green)
		}

		burnStr := fmt.Sprintf("%.2fx", row.BurnRate)
		burnStyle := lipgloss.NewStyle()
		if row.BurnRate > 2 {
			burnStyle = burnStyle.Foreground(Red)
		} else if row.BurnRate > 1 {
			burnStyle = burnStyle.Foreground(Yellow)
		}

		line := fmt.Sprintf("%-20s %-25s %10s %10s %12s %10s %10s",
			row.Service,
			row.Name,
			fmt.Sprintf("%.3f%%", row.Current),
			fmt.Sprintf("%.3f%%", row.Target),
			budgetStyle.Render(budgetStr),
			burnStyle.Render(burnStr),
			statusStr,
		)

		b.WriteString(cursor + style.Render(line) + "\n")
	}

	// Detail panel for selected row
	if len(m.rows) > 0 && m.cursor < len(m.rows) {
		selected := m.rows[m.cursor]
		b.WriteString("\n")
		detail := lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(Primary).
			Padding(1, 2).
			Width(60).
			Render(
				lipgloss.NewStyle().Bold(true).Foreground(Primary).Render(selected.Service+" / "+selected.Name) + "\n\n" +
					KeyValue("Current SLI", fmt.Sprintf("%.4f%%", selected.Current)) + "\n" +
					KeyValue("Target", fmt.Sprintf("%.4f%%", selected.Target)) + "\n" +
					KeyValue("Budget Remaining", fmt.Sprintf("%.1f%%", selected.BudgetPct)) + "\n" +
					KeyValue("Burn Rate", fmt.Sprintf("%.3fx", selected.BurnRate)) + "\n" +
					ProgressBar(100-selected.BudgetPct, 30, "Budget Consumed"),
			)
		b.WriteString(detail + "\n")
	}

	// Footer
	footer := lipgloss.NewStyle().
		Foreground(Gray).
		MarginTop(1).
		Render("  ↑/↓ navigate • q quit")
	b.WriteString("\n" + footer)

	return b.String()
}
