package notifications

import (
	"strings"
	"testing"
)

// mockNotifier implements Notifier for testing.
type mockNotifier struct {
	name       string
	supported  map[EventType]bool
	notifyErr  error
	notifyCalls []Event
}

func (m *mockNotifier) Name() string { return m.name }

func (m *mockNotifier) Supports(et EventType) bool {
	if len(m.supported) == 0 {
		return true
	}
	return m.supported[et]
}

func (m *mockNotifier) Notify(event Event) error {
	m.notifyCalls = append(m.notifyCalls, event)
	return m.notifyErr
}

func TestDispatcher_Empty(t *testing.T) {
	d := NewDispatcher()
	if err := d.Dispatch(Event{Type: EventIncidentCreated}); err != nil {
		t.Fatalf("expected nil error for empty dispatcher, got: %v", err)
	}
}

func TestDispatcher_FansOut(t *testing.T) {
	n1 := &mockNotifier{name: "n1"}
	n2 := &mockNotifier{name: "n2"}

	d := NewDispatcher(n1, n2)
	event := Event{Type: EventIncidentCreated, Payload: "test"}

	if err := d.Dispatch(event); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(n1.notifyCalls) != 1 {
		t.Errorf("n1 expected 1 call, got %d", len(n1.notifyCalls))
	}
	if len(n2.notifyCalls) != 1 {
		t.Errorf("n2 expected 1 call, got %d", len(n2.notifyCalls))
	}
}

func TestDispatcher_SkipsUnsupported(t *testing.T) {
	n1 := &mockNotifier{
		name:      "incidents-only",
		supported: map[EventType]bool{EventIncidentCreated: true},
	}
	n2 := &mockNotifier{
		name:      "budget-only",
		supported: map[EventType]bool{EventBudgetAlert: true},
	}

	d := NewDispatcher(n1, n2)
	d.Dispatch(Event{Type: EventIncidentCreated})

	if len(n1.notifyCalls) != 1 {
		t.Errorf("n1 expected 1 call, got %d", len(n1.notifyCalls))
	}
	if len(n2.notifyCalls) != 0 {
		t.Errorf("n2 expected 0 calls, got %d", len(n2.notifyCalls))
	}
}

func TestDispatcher_PartialFailure(t *testing.T) {
	n1 := &mockNotifier{name: "ok-notifier"}
	n2 := &mockNotifier{
		name:      "fail-notifier",
		notifyErr: errForTest("send failed"),
	}

	d := NewDispatcher(n1, n2)
	err := d.Dispatch(Event{Type: EventIncidentCreated})

	if err == nil {
		t.Fatal("expected error for partial failure")
	}
	if !strings.Contains(err.Error(), "fail-notifier") {
		t.Errorf("error should mention notifier name, got: %v", err)
	}
	if !strings.Contains(err.Error(), "send failed") {
		t.Errorf("error should contain underlying message, got: %v", err)
	}
	// ok-notifier should still have been called
	if len(n1.notifyCalls) != 1 {
		t.Errorf("ok-notifier expected 1 call despite peer failure, got %d", len(n1.notifyCalls))
	}
}

func TestDispatcher_AddNotifier(t *testing.T) {
	d := NewDispatcher()
	n := &mockNotifier{name: "added"}
	d.AddNotifier(n)

	d.Dispatch(Event{Type: EventSLOBreach})
	if len(n.notifyCalls) != 1 {
		t.Errorf("expected 1 call after AddNotifier, got %d", len(n.notifyCalls))
	}
}

// errForTest is a simple error type for testing.
type errForTest string

func (e errForTest) Error() string { return string(e) }
