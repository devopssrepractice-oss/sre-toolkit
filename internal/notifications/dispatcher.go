package notifications

import (
	"fmt"
	"strings"
)

// Dispatcher fans out events to multiple notifiers.
type Dispatcher struct {
	notifiers []Notifier
}

// NewDispatcher creates a dispatcher with the given notifiers.
func NewDispatcher(notifiers ...Notifier) *Dispatcher {
	return &Dispatcher{notifiers: notifiers}
}

// AddNotifier registers an additional notifier.
func (d *Dispatcher) AddNotifier(n Notifier) {
	d.notifiers = append(d.notifiers, n)
}

// Dispatch sends an event to all notifiers that support it.
// Returns a combined error if any notifiers fail (best-effort delivery).
func (d *Dispatcher) Dispatch(event Event) error {
	var errs []string
	for _, n := range d.notifiers {
		if !n.Supports(event.Type) {
			continue
		}
		if err := n.Notify(event); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", n.Name(), err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("notification errors: %s", strings.Join(errs, "; "))
	}
	return nil
}
