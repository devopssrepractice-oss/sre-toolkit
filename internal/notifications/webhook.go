package notifications

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// WebhookNotifier sends events to an HTTP webhook endpoint.
type WebhookNotifier struct {
	name       string
	url        string
	headers    map[string]string
	events     map[EventType]bool
	httpClient *http.Client
}

// NewWebhookNotifier creates a webhook notifier.
// events is a list of event type strings this webhook should receive.
// An empty events list means all events.
func NewWebhookNotifier(name, url string, headers map[string]string, events []string) (*WebhookNotifier, error) {
	if !strings.HasPrefix(url, "https://") {
		return nil, fmt.Errorf("webhook URL must use HTTPS: %s", url)
	}

	eventSet := make(map[EventType]bool)
	for _, e := range events {
		eventSet[EventType(e)] = true
	}

	return &WebhookNotifier{
		name:    name,
		url:     url,
		headers: headers,
		events:  eventSet,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}, nil
}

func (w *WebhookNotifier) Name() string {
	return w.name
}

func (w *WebhookNotifier) Supports(eventType EventType) bool {
	if len(w.events) == 0 {
		return true
	}
	return w.events[eventType]
}

func (w *WebhookNotifier) Notify(event Event) error {
	if !w.Supports(event.Type) {
		return nil
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshaling webhook payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, w.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating webhook request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "sre-toolkit/1.0")
	for k, v := range w.headers {
		req.Header.Set(k, v)
	}

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending webhook to %s: %w", w.name, err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook %s returned status %d", w.name, resp.StatusCode)
	}

	return nil
}
