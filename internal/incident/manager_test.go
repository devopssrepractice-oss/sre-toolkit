package incident

import (
	"strings"
	"testing"

	"github.com/devopssrepractice/sre-toolkit/internal/storage"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	store, err := storage.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	return NewManager(store)
}

// =============================================================================
// Create
// =============================================================================

func TestCreate(t *testing.T) {
	mgr := newTestManager(t)

	inc, err := mgr.Create("API down", "Gateway returning 502", models.SeverityP1, "oncall@team.com")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if inc.ID == "" {
		t.Error("expected non-empty ID")
	}
	if !strings.HasPrefix(inc.ID, "inc-") {
		t.Errorf("expected ID prefix 'inc-', got %q", inc.ID)
	}
	if inc.Title != "API down" {
		t.Errorf("title: %q", inc.Title)
	}
	if inc.Description != "Gateway returning 502" {
		t.Errorf("description: %q", inc.Description)
	}
	if inc.Severity != models.SeverityP1 {
		t.Errorf("severity: %q", inc.Severity)
	}
	if inc.Status != models.StatusOpen {
		t.Errorf("status: %q", inc.Status)
	}
	if inc.Commander != "oncall@team.com" {
		t.Errorf("commander: %q", inc.Commander)
	}
	if len(inc.Timeline) != 1 {
		t.Fatalf("expected 1 timeline event, got %d", len(inc.Timeline))
	}
	if inc.Timeline[0].Type != "status_change" {
		t.Errorf("event type: %q", inc.Timeline[0].Type)
	}
	if inc.CreatedAt.IsZero() {
		t.Error("created_at should be set")
	}
	if inc.Roles[models.RoleCommander] != "oncall@team.com" {
		t.Errorf("commander role: %q", inc.Roles[models.RoleCommander])
	}
}

// =============================================================================
// Get
// =============================================================================

func TestGet(t *testing.T) {
	mgr := newTestManager(t)

	inc, _ := mgr.Create("test", "", models.SeverityP3, "")

	got, err := mgr.Get(inc.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != inc.ID {
		t.Errorf("ID mismatch: %q vs %q", got.ID, inc.ID)
	}
	if got.Title != "test" {
		t.Errorf("title: %q", got.Title)
	}
}

func TestGet_NotFound(t *testing.T) {
	mgr := newTestManager(t)

	_, err := mgr.Get("nonexistent-id")
	if err == nil {
		t.Fatal("expected error for nonexistent ID")
	}
}

// =============================================================================
// List
// =============================================================================

func TestList(t *testing.T) {
	mgr := newTestManager(t)

	mgr.Create("inc-1", "", models.SeverityP1, "")
	mgr.Create("inc-2", "", models.SeverityP2, "")
	mgr.Create("inc-3", "", models.SeverityP3, "")

	t.Run("all incidents", func(t *testing.T) {
		incidents, err := mgr.List("")
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(incidents) != 3 {
			t.Errorf("expected 3, got %d", len(incidents))
		}
	})

	t.Run("filter by status", func(t *testing.T) {
		incidents, err := mgr.List("open")
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(incidents) != 3 {
			t.Errorf("expected 3 open, got %d", len(incidents))
		}

		incidents, err = mgr.List("resolved")
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(incidents) != 0 {
			t.Errorf("expected 0 resolved, got %d", len(incidents))
		}
	})
}

// =============================================================================
// UpdateStatus / State Machine
// =============================================================================

func TestUpdateStatus_ValidTransitions(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("test", "", models.SeverityP2, "")

	// open → investigating
	updated, err := mgr.UpdateStatus(inc.ID, models.StatusInvestigating, "Looking into it", "ops")
	if err != nil {
		t.Fatalf("open → investigating: %v", err)
	}
	if updated.Status != models.StatusInvestigating {
		t.Errorf("expected investigating, got %q", updated.Status)
	}

	// investigating → mitigated
	updated, err = mgr.UpdateStatus(inc.ID, models.StatusMitigated, "Applied fix", "ops")
	if err != nil {
		t.Fatalf("investigating → mitigated: %v", err)
	}
	if updated.Status != models.StatusMitigated {
		t.Errorf("expected mitigated, got %q", updated.Status)
	}

	// mitigated → resolved
	updated, err = mgr.UpdateStatus(inc.ID, models.StatusResolved, "Confirmed fix", "ops")
	if err != nil {
		t.Fatalf("mitigated → resolved: %v", err)
	}
	if updated.Status != models.StatusResolved {
		t.Errorf("expected resolved, got %q", updated.Status)
	}
	if updated.ResolvedAt == nil {
		t.Error("resolved_at should be set")
	}
}

func TestUpdateStatus_InvalidTransition(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("test", "", models.SeverityP2, "")

	// Resolve the incident first
	mgr.UpdateStatus(inc.ID, models.StatusResolved, "", "")

	// resolved → open (invalid)
	_, err := mgr.UpdateStatus(inc.ID, models.StatusOpen, "", "")
	if err == nil {
		t.Fatal("expected error for resolved → open transition")
	}
}

func TestUpdateStatus_DirectToResolved(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("test", "", models.SeverityP3, "")

	// open → resolved (valid shortcut)
	updated, err := mgr.UpdateStatus(inc.ID, models.StatusResolved, "Quick fix", "ops")
	if err != nil {
		t.Fatalf("open → resolved: %v", err)
	}
	if updated.Status != models.StatusResolved {
		t.Errorf("expected resolved, got %q", updated.Status)
	}
}

func TestUpdateStatus_TimelineGrows(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("test", "", models.SeverityP2, "")

	mgr.UpdateStatus(inc.ID, models.StatusInvestigating, "note1", "user1")
	mgr.UpdateStatus(inc.ID, models.StatusMitigated, "note2", "user2")

	got, _ := mgr.Get(inc.ID)
	// 1 create + 2 updates = 3 events
	if len(got.Timeline) != 3 {
		t.Errorf("expected 3 timeline events, got %d", len(got.Timeline))
	}
}

// =============================================================================
// AddNote
// =============================================================================

func TestAddNote(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("test", "", models.SeverityP3, "")

	updated, err := mgr.AddNote(inc.ID, "Investigating root cause", "engineer")
	if err != nil {
		t.Fatalf("AddNote: %v", err)
	}

	if len(updated.Timeline) != 2 {
		t.Fatalf("expected 2 events, got %d", len(updated.Timeline))
	}
	lastEvent := updated.Timeline[len(updated.Timeline)-1]
	if lastEvent.Type != "note" {
		t.Errorf("expected type 'note', got %q", lastEvent.Type)
	}
	if lastEvent.Description != "Investigating root cause" {
		t.Errorf("description: %q", lastEvent.Description)
	}
	if lastEvent.Author != "engineer" {
		t.Errorf("author: %q", lastEvent.Author)
	}
}

// =============================================================================
// Resolve
// =============================================================================

func TestResolve(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("test", "", models.SeverityP1, "")

	resolved, err := mgr.Resolve(inc.ID, "Root cause: bad deploy", "ops")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if resolved.Status != models.StatusResolved {
		t.Errorf("expected resolved, got %q", resolved.Status)
	}
	if resolved.ResolvedAt == nil {
		t.Error("resolved_at should be set")
	}
}

// =============================================================================
// Postmortem
// =============================================================================

func TestGeneratePostmortem(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("API outage", "Complete API failure", models.SeverityP1, "commander")
	mgr.AddNote(inc.ID, "Identified: bad DNS config", "eng")
	mgr.Resolve(inc.ID, "Reverted DNS change", "eng")

	pm, err := mgr.GeneratePostmortem(inc.ID)
	if err != nil {
		t.Fatalf("GeneratePostmortem: %v", err)
	}

	if pm.IncidentID != inc.ID {
		t.Errorf("incident ID: %q", pm.IncidentID)
	}
	if !strings.Contains(pm.Title, "API outage") {
		t.Errorf("title should contain incident title: %q", pm.Title)
	}
	if !strings.Contains(pm.Summary, "P1") {
		t.Errorf("summary should mention severity: %q", pm.Summary)
	}
	if len(pm.Timeline) < 3 {
		t.Errorf("expected >= 3 timeline events, got %d", len(pm.Timeline))
	}
	if len(pm.ActionItems) == 0 {
		t.Error("expected action item placeholders")
	}
	if len(pm.Lessons) == 0 {
		t.Error("expected lesson placeholders")
	}
	if pm.GeneratedAt.IsZero() {
		t.Error("generated_at should be set")
	}
}

func TestGeneratePostmortem_NotResolved(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("test", "", models.SeverityP2, "")

	_, err := mgr.GeneratePostmortem(inc.ID)
	if err == nil {
		t.Fatal("expected error for unresolved incident")
	}
}

// =============================================================================
// PostmortemToMarkdown
// =============================================================================

func TestPostmortemToMarkdown(t *testing.T) {
	mgr := newTestManager(t)
	inc, _ := mgr.Create("Latency spike", "", models.SeverityP2, "ops")
	mgr.Resolve(inc.ID, "Fixed", "ops")
	pm, _ := mgr.GeneratePostmortem(inc.ID)

	md := PostmortemToMarkdown(pm)

	checks := []string{
		"# Postmortem:",
		"**Incident ID:**",
		"## Summary",
		"## Impact",
		"## Root Cause",
		"## Timeline",
		"| Time | Type |",
		"## Action Items",
		"## Lessons Learned",
	}

	for _, check := range checks {
		if !strings.Contains(md, check) {
			t.Errorf("markdown missing %q", check)
		}
	}
}

// =============================================================================
// isValidTransition
// =============================================================================

func TestIsValidTransition(t *testing.T) {
	tests := []struct {
		from  models.IncidentStatus
		to    models.IncidentStatus
		valid bool
	}{
		{models.StatusOpen, models.StatusInvestigating, true},
		{models.StatusOpen, models.StatusMitigated, true},
		{models.StatusOpen, models.StatusResolved, true},
		{models.StatusInvestigating, models.StatusMitigated, true},
		{models.StatusInvestigating, models.StatusResolved, true},
		{models.StatusMitigated, models.StatusResolved, true},
		{models.StatusMitigated, models.StatusInvestigating, true},
		{models.StatusResolved, models.StatusOpen, false},
		{models.StatusResolved, models.StatusInvestigating, false},
		{models.StatusResolved, models.StatusMitigated, false},
		{models.StatusOpen, models.StatusOpen, false},
	}

	for _, tt := range tests {
		name := string(tt.from) + " → " + string(tt.to)
		t.Run(name, func(t *testing.T) {
			got := isValidTransition(tt.from, tt.to)
			if got != tt.valid {
				t.Errorf("isValidTransition(%q, %q) = %v, want %v", tt.from, tt.to, got, tt.valid)
			}
		})
	}
}
