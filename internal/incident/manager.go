package incident

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/devopssrepractice/sre-toolkit/internal/storage"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/google/uuid"
)

const collectionName = "incidents"

// Manager handles incident lifecycle operations.
type Manager struct {
	store storage.Store
}

// NewManager creates a new incident manager.
func NewManager(store storage.Store) *Manager {
	return &Manager{store: store}
}

// Create creates a new incident.
func (m *Manager) Create(title, description string, severity models.Severity, commander string) (*models.Incident, error) {
	now := time.Now()

	incident := &models.Incident{
		ID:          generateID(),
		Title:       title,
		Description: description,
		Severity:    severity,
		Status:      models.StatusOpen,
		Commander:   commander,
		Roles:       make(map[models.IncidentRole]string),
		Timeline: []models.TimelineEvent{
			{
				Timestamp:   now,
				Type:        "status_change",
				Description: fmt.Sprintf("Incident created — Severity: %s", severity),
				Author:      commander,
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	if commander != "" {
		incident.Roles[models.RoleCommander] = commander
	}

	if err := m.save(incident); err != nil {
		return nil, err
	}

	return incident, nil
}

// Get retrieves an incident by ID.
func (m *Manager) Get(id string) (*models.Incident, error) {
	data, err := m.store.Load(collectionName, id)
	if err != nil {
		return nil, err
	}

	var incident models.Incident
	if err := json.Unmarshal(data, &incident); err != nil {
		return nil, fmt.Errorf("parsing incident: %w", err)
	}

	return &incident, nil
}

// List returns all incidents, optionally filtered by status.
func (m *Manager) List(statusFilter string) ([]models.Incident, error) {
	keys, err := m.store.List(collectionName)
	if err != nil {
		return nil, err
	}

	var incidents []models.Incident
	for _, key := range keys {
		data, err := m.store.Load(collectionName, key)
		if err != nil {
			continue
		}

		var incident models.Incident
		if err := json.Unmarshal(data, &incident); err != nil {
			continue
		}

		if statusFilter != "" && string(incident.Status) != statusFilter {
			continue
		}

		incidents = append(incidents, incident)
	}

	return incidents, nil
}

// UpdateStatus transitions the incident to a new status.
func (m *Manager) UpdateStatus(id string, newStatus models.IncidentStatus, note, author string) (*models.Incident, error) {
	incident, err := m.Get(id)
	if err != nil {
		return nil, err
	}

	// Validate state transition
	if !isValidTransition(incident.Status, newStatus) {
		return nil, fmt.Errorf("invalid status transition: %s → %s", incident.Status, newStatus)
	}

	now := time.Now()
	incident.Status = newStatus
	incident.UpdatedAt = now

	eventDescription := fmt.Sprintf("Status changed: %s → %s", incident.Status, newStatus)
	if note != "" {
		eventDescription += " — " + note
	}

	incident.Timeline = append(incident.Timeline, models.TimelineEvent{
		Timestamp:   now,
		Type:        "status_change",
		Description: eventDescription,
		Author:      author,
	})

	if newStatus == models.StatusResolved {
		incident.ResolvedAt = &now
	}

	if err := m.save(incident); err != nil {
		return nil, err
	}

	return incident, nil
}

// AddNote adds a note to the incident timeline.
func (m *Manager) AddNote(id, note, author string) (*models.Incident, error) {
	incident, err := m.Get(id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	incident.UpdatedAt = now
	incident.Timeline = append(incident.Timeline, models.TimelineEvent{
		Timestamp:   now,
		Type:        "note",
		Description: note,
		Author:      author,
	})

	if err := m.save(incident); err != nil {
		return nil, err
	}

	return incident, nil
}

// Resolve marks the incident as resolved.
func (m *Manager) Resolve(id, note, author string) (*models.Incident, error) {
	return m.UpdateStatus(id, models.StatusResolved, note, author)
}

// GeneratePostmortem creates a post-incident review template from the incident.
func (m *Manager) GeneratePostmortem(id string) (*models.Postmortem, error) {
	incident, err := m.Get(id)
	if err != nil {
		return nil, err
	}

	if incident.Status != models.StatusResolved {
		return nil, fmt.Errorf("incident must be resolved before generating postmortem (current: %s)", incident.Status)
	}

	return &models.Postmortem{
		IncidentID:  incident.ID,
		Title:       fmt.Sprintf("Postmortem: %s", incident.Title),
		Summary:     fmt.Sprintf("[TODO: Summarize the incident]\n\nSeverity: %s\nDuration: %s", incident.Severity, formatDuration(incident)),
		Impact:      "[TODO: Describe the user/business impact]",
		RootCause:   "[TODO: Describe the root cause]",
		Timeline:    incident.Timeline,
		ActionItems: []string{"[TODO: Action item 1]", "[TODO: Action item 2]"},
		Lessons:     []string{"[TODO: Lesson learned 1]", "[TODO: Lesson learned 2]"},
		GeneratedAt: time.Now(),
	}, nil
}

// PostmortemToMarkdown renders a postmortem as Markdown.
func PostmortemToMarkdown(pm *models.Postmortem) string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("# %s\n\n", pm.Title))
	b.WriteString(fmt.Sprintf("**Incident ID:** %s  \n", pm.IncidentID))
	b.WriteString(fmt.Sprintf("**Generated:** %s\n\n", pm.GeneratedAt.Format(time.RFC3339)))

	b.WriteString("## Summary\n\n")
	b.WriteString(pm.Summary + "\n\n")

	b.WriteString("## Impact\n\n")
	b.WriteString(pm.Impact + "\n\n")

	b.WriteString("## Root Cause\n\n")
	b.WriteString(pm.RootCause + "\n\n")

	b.WriteString("## Timeline\n\n")
	b.WriteString("| Time | Type | Description | Author |\n")
	b.WriteString("|------|------|-------------|--------|\n")
	for _, event := range pm.Timeline {
		// Security: escape markdown special characters in user-controlled fields
		// to prevent markdown injection attacks.
		safeDesc := escapeMarkdownTableCell(event.Description)
		safeAuthor := escapeMarkdownTableCell(event.Author)
		b.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n",
			event.Timestamp.Format("15:04:05"),
			escapeMarkdownTableCell(event.Type),
			safeDesc,
			safeAuthor,
		))
	}
	b.WriteString("\n")

	b.WriteString("## Action Items\n\n")
	for i, item := range pm.ActionItems {
		b.WriteString(fmt.Sprintf("- [ ] %d. %s\n", i+1, item))
	}
	b.WriteString("\n")

	b.WriteString("## Lessons Learned\n\n")
	for i, lesson := range pm.Lessons {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, lesson))
	}

	return b.String()
}

func (m *Manager) save(incident *models.Incident) error {
	data, err := json.MarshalIndent(incident, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling incident: %w", err)
	}

	return m.store.Save(collectionName, incident.ID, data)
}

func isValidTransition(from, to models.IncidentStatus) bool {
	transitions := map[models.IncidentStatus][]models.IncidentStatus{
		models.StatusOpen:          {models.StatusInvestigating, models.StatusMitigated, models.StatusResolved},
		models.StatusInvestigating: {models.StatusMitigated, models.StatusResolved},
		models.StatusMitigated:     {models.StatusResolved, models.StatusInvestigating},
		models.StatusResolved:      {}, // Terminal state
	}

	allowed, ok := transitions[from]
	if !ok {
		return false
	}

	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

func generateID() string {
	id := uuid.New().String()
	return "inc-" + id[:8]
}

func formatDuration(incident *models.Incident) string {
	if incident.ResolvedAt == nil {
		return "ongoing"
	}
	d := incident.ResolvedAt.Sub(incident.CreatedAt)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
}

// escapeMarkdownTableCell escapes characters that break markdown table formatting
// or could inject content into adjacent cells.
func escapeMarkdownTableCell(s string) string {
	// Replace pipe characters that break table structure
	s = strings.ReplaceAll(s, "|", "\\|")
	// Replace newlines that break table rows
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}
