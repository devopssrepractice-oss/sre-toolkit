package incident

import (
	"testing"

	"github.com/spf13/viper"
)

// =============================================================================
// Cmd (parent command structure)
// =============================================================================

func TestCmd_SubCommands(t *testing.T) {
	names := map[string]bool{}
	for _, c := range Cmd.Commands() {
		names[c.Name()] = true
	}
	for _, name := range []string{"create", "update", "resolve", "list", "timeline", "postmortem", "escalate"} {
		if !names[name] {
			t.Errorf("missing subcommand %q", name)
		}
	}
}

// =============================================================================
// incident create
// =============================================================================

func TestCreateCmd(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)

	createTitle = "API Down"
	createDescription = "502 errors on gateway"
	createSeverity = "P1"
	createCommander = "oncall@team.com"

	err := runCreate(createCmd, nil)
	if err != nil {
		t.Fatalf("runCreate: %v", err)
	}
}

// =============================================================================
// incident list
// =============================================================================

func TestListCmd_Empty(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)

	listStatusFilter = ""

	err := runListIncidents(listCmd, nil)
	if err != nil {
		t.Fatalf("runListIncidents: %v", err)
	}
}

func TestListCmd_WithIncidents(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)

	// Create an incident first
	createTitle = "Test"
	createDescription = ""
	createSeverity = "P3"
	createCommander = ""
	runCreate(createCmd, nil)

	listStatusFilter = ""
	err := runListIncidents(listCmd, nil)
	if err != nil {
		t.Fatalf("runListIncidents: %v", err)
	}
}

func TestListCmd_WithFilter(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)

	createTitle = "Test"
	createSeverity = "P3"
	createDescription = ""
	createCommander = ""
	runCreate(createCmd, nil)

	listStatusFilter = "resolved"
	err := runListIncidents(listCmd, nil)
	if err != nil {
		t.Fatalf("runListIncidents: %v", err)
	}
}

// =============================================================================
// incident lifecycle: create → update → resolve → timeline → postmortem
// =============================================================================

func TestIncidentLifecycle(t *testing.T) {
	dir := t.TempDir()
	viper.Reset()
	viper.Set("storage.path", dir)

	// Step 1: Create
	createTitle = "Lifecycle Test Incident"
	createDescription = "Testing full lifecycle"
	createSeverity = "P1"
	createCommander = "engineer"
	if err := runCreate(createCmd, nil); err != nil {
		t.Fatalf("create: %v", err)
	}

	// Get the incident ID from storage — list incidents to find it
	store, err := getStore()
	if err != nil {
		t.Fatalf("getStore: %v", err)
	}
	keys, err := store.List("incidents")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(keys) == 0 {
		t.Fatal("expected at least 1 incident in storage")
	}
	incID := keys[0]

	// Step 2: Update to investigating
	updateStatus = "investigating"
	updateNote = "Looking into logs"
	updateAuthor = "engineer"
	if err := runUpdate(updateCmd, []string{incID}); err != nil {
		t.Fatalf("update: %v", err)
	}

	// Step 3: Timeline
	if err := runTimeline(timelineCmd, []string{incID}); err != nil {
		t.Fatalf("timeline: %v", err)
	}

	// Step 4: Resolve
	resolveNote = "Root cause: bad deploy"
	if err := runResolve(resolveCmd, []string{incID}); err != nil {
		t.Fatalf("resolve: %v", err)
	}

	// Step 5: Postmortem
	if err := runPostmortem(postmortemCmd, []string{incID}); err != nil {
		t.Fatalf("postmortem: %v", err)
	}
}
