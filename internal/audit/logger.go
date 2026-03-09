package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Event represents a security-relevant audit event.
type Event struct {
	Timestamp time.Time         `json:"timestamp"`
	Action    string            `json:"action"`
	Actor     string            `json:"actor,omitempty"`
	Resource  string            `json:"resource,omitempty"`
	Details   map[string]string `json:"details,omitempty"`
	Success   bool              `json:"success"`
}

// Logger writes audit events to a structured log file.
type Logger struct {
	mu      sync.Mutex
	logFile string
}

// NewLogger creates an audit logger that writes to the given file path.
// The directory is created if it doesn't exist.
func NewLogger(logDir string) (*Logger, error) {
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return nil, fmt.Errorf("creating audit log directory: %w", err)
	}

	logFile := filepath.Join(logDir, "audit.log")
	return &Logger{logFile: logFile}, nil
}

// Log writes an audit event atomically as a single JSON line.
func (l *Logger) Log(event Event) error {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshaling audit event: %w", err)
	}
	data = append(data, '\n')

	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.OpenFile(l.logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("opening audit log: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("writing audit event: %w", err)
	}
	return nil
}

// LogAction is a convenience method for logging a simple action.
func (l *Logger) LogAction(action, resource string, success bool) error {
	return l.Log(Event{
		Action:   action,
		Resource: resource,
		Success:  success,
	})
}
