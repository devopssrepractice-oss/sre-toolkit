package notifications

import "github.com/devopssrepractice-oss/sre-toolkit/pkg/models"

// EventType identifies the kind of notification event.
type EventType string

const (
	EventIncidentCreated  EventType = "incident.created"
	EventIncidentUpdated  EventType = "incident.updated"
	EventIncidentResolved EventType = "incident.resolved"
	EventBudgetAlert      EventType = "budget.alert"
	EventSLOBreach        EventType = "slo.breach"
)

// Event represents a notification event with typed payload.
type Event struct {
	Type     EventType   `json:"type"`
	Payload  interface{} `json:"payload"`
}

// Notifier can send notification events to an external system.
type Notifier interface {
	// Name returns a human-readable identifier for this notifier.
	Name() string

	// Notify sends an event. Returns nil on success.
	Notify(event Event) error

	// Supports returns true if this notifier handles the given event type.
	Supports(eventType EventType) bool
}

// IncidentPayload is the notification payload for incident events.
type IncidentPayload struct {
	Incident *models.Incident `json:"incident"`
}

// BudgetPayload is the notification payload for budget alert events.
type BudgetPayload struct {
	Report *models.BudgetReport `json:"report"`
}
