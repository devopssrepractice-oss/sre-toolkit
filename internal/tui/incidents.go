package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Incident TUI Model ──────────────────────────────────────────────────────

// IncidentRow represents an incident for the interactive view.
type IncidentRow struct {
	ID        string
	Title     string
	Severity  string
	Status    string
	Commander string
	Created   string
	Timeline  []TimelineEvent
}

// TimelineEvent represents a single event in the incident timeline.
type TimelineEvent struct {
	Timestamp   string
	Type        string
	Description string
	Author      string
}

// IncidentModel is the bubbletea model for the incident viewer.
type IncidentModel struct {
	incidents  []IncidentRow
	cursor     int
	showDetail bool
	quitting   bool
}

type incidentKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Enter  key.Binding
	Back   key.Binding
	Quit   key.Binding
}

var incidentKeys = incidentKeyMap{
	Up:    key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:  key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Enter: key.NewBinding(key.WithKeys("enter", "l"), key.WithHelp("enter", "view details")),
	Back:  key.NewBinding(key.WithKeys("esc", "h"), key.WithHelp("esc", "back")),
	Quit:  key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
}

// NewIncidentViewer creates a new incident viewer model.
func NewIncidentViewer(incidents []IncidentRow) IncidentModel {
	return IncidentModel{
		incidents: incidents,
	}
}

func (m IncidentModel) Init() tea.Cmd {
	return nil
}

func (m IncidentModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.showDetail {
			switch {
			case key.Matches(msg, incidentKeys.Back):
				m.showDetail = false
			case key.Matches(msg, incidentKeys.Quit):
				m.quitting = true
				return m, tea.Quit
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, incidentKeys.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, incidentKeys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, incidentKeys.Down):
			if m.cursor < len(m.incidents)-1 {
				m.cursor++
			}
		case key.Matches(msg, incidentKeys.Enter):
			if len(m.incidents) > 0 {
				m.showDetail = true
			}
		}
	}

	return m, nil
}

func (m IncidentModel) View() string {
	if m.quitting {
		return ""
	}

	if m.showDetail && len(m.incidents) > 0 {
		return m.renderDetail()
	}

	return m.renderList()
}

func (m IncidentModel) renderList() string {
	var b strings.Builder

	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(Primary).
		MarginBottom(1).
		Render("  🚨 SRE Toolkit — Incident Commander")
	b.WriteString(header + "\n\n")

	// Column headers
	headerLine := lipgloss.NewStyle().
		Foreground(Secondary).
		Bold(true).
		Render(fmt.Sprintf("  %-14s %-35s %-10s %-16s %-20s %-16s",
			"ID", "TITLE", "SEVERITY", "STATUS", "COMMANDER", "CREATED"))
	b.WriteString(headerLine + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(Gray).Render("  "+strings.Repeat("─", 110)) + "\n")

	for i, inc := range m.incidents {
		cursor := "  "
		style := lipgloss.NewStyle()
		if i == m.cursor {
			cursor = lipgloss.NewStyle().Foreground(Primary).Bold(true).Render("▸ ")
			style = style.Bold(true)
		}

		shortID := inc.ID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}

		line := fmt.Sprintf("%-14s %-35s %-10s %-16s %-20s %-16s",
			shortID,
			truncate(inc.Title, 33),
			SeverityStyle(inc.Severity).Render(inc.Severity),
			StatusIcon(inc.Status),
			inc.Commander,
			inc.Created,
		)

		b.WriteString(cursor + style.Render(line) + "\n")
	}

	if len(m.incidents) == 0 {
		b.WriteString(DimText.Render("  No incidents found.") + "\n")
	}

	footer := lipgloss.NewStyle().
		Foreground(Gray).
		MarginTop(1).
		Render("  ↑/↓ navigate • enter view details • q quit")
	b.WriteString("\n" + footer)

	return b.String()
}

func (m IncidentModel) renderDetail() string {
	inc := m.incidents[m.cursor]
	var b strings.Builder

	// Title bar
	titleBar := lipgloss.NewStyle().
		Bold(true).
		Foreground(Primary).
		Render(fmt.Sprintf("  🚨 Incident: %s", inc.ID))
	b.WriteString(titleBar + "\n\n")

	// Info panel
	info := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(Primary).
		Padding(1, 2).
		Width(70).
		Render(
			BoldWhite.Render(inc.Title) + "\n\n" +
				KeyValue("Severity", SeverityStyle(inc.Severity).Render(inc.Severity)) + "\n" +
				KeyValue("Status", StatusIcon(inc.Status)) + "\n" +
				KeyValue("Commander", inc.Commander) + "\n" +
				KeyValue("Created", inc.Created),
		)
	b.WriteString(info + "\n\n")

	// Timeline
	if len(inc.Timeline) > 0 {
		b.WriteString(Subtitle.Render("  📋 Timeline") + "\n\n")

		for _, event := range inc.Timeline {
			icon := "  "
			switch event.Type {
			case "status_change":
				icon = StatusWarning.Render("🔄")
			case "note":
				icon = StatusInfo.Render("📝")
			case "action":
				icon = StatusHealthy.Render("⚡")
			default:
				icon = DimText.Render("●")
			}

			b.WriteString(TimelineEntry(icon, event.Timestamp, event.Description, event.Author) + "\n")
		}
	}

	footer := lipgloss.NewStyle().
		Foreground(Gray).
		MarginTop(1).
		Render("  esc back • q quit")
	b.WriteString("\n" + footer)

	return b.String()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
