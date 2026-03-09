package notifications

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewWebhookNotifier_RejectsNonHTTPS(t *testing.T) {
	_, err := NewWebhookNotifier("test", "http://example.com/hook", nil, nil)
	if err == nil {
		t.Fatal("expected error for non-HTTPS URL")
	}
}

func TestNewWebhookNotifier_AcceptsHTTPS(t *testing.T) {
	n, err := NewWebhookNotifier("test", "https://example.com/hook", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Name() != "test" {
		t.Errorf("expected name 'test', got %q", n.Name())
	}
}

func TestWebhookNotifier_SupportsAll(t *testing.T) {
	n, _ := NewWebhookNotifier("all", "https://example.com/hook", nil, nil)

	for _, et := range []EventType{EventIncidentCreated, EventBudgetAlert, EventSLOBreach} {
		if !n.Supports(et) {
			t.Errorf("expected Supports(%s) = true with empty event filter", et)
		}
	}
}

func TestWebhookNotifier_SupportsFiltered(t *testing.T) {
	n, _ := NewWebhookNotifier("filtered", "https://example.com/hook", nil,
		[]string{string(EventIncidentCreated), string(EventIncidentResolved)})

	if !n.Supports(EventIncidentCreated) {
		t.Error("expected Supports(incident.created) = true")
	}
	if !n.Supports(EventIncidentResolved) {
		t.Error("expected Supports(incident.resolved) = true")
	}
	if n.Supports(EventBudgetAlert) {
		t.Error("expected Supports(budget.alert) = false")
	}
}

func TestWebhookNotifier_Notify(t *testing.T) {
	var receivedBody []byte
	var receivedHeaders http.Header

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		receivedHeaders = r.Header
		body, _ := io.ReadAll(r.Body)
		receivedBody = body
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	n, err := NewWebhookNotifier("test-hook", server.URL, map[string]string{
		"X-Custom": "my-value",
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Use the test server's TLS client to skip cert verification
	n.httpClient = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	event := Event{
		Type:    EventIncidentCreated,
		Payload: map[string]string{"test": "value"},
	}

	if err := n.Notify(event); err != nil {
		t.Fatalf("Notify failed: %v", err)
	}

	// Verify body
	var decoded Event
	if err := json.Unmarshal(receivedBody, &decoded); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if decoded.Type != EventIncidentCreated {
		t.Errorf("expected event type %s, got %s", EventIncidentCreated, decoded.Type)
	}

	// Verify headers
	if ct := receivedHeaders.Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}
	if ua := receivedHeaders.Get("User-Agent"); ua != "sre-toolkit/1.0" {
		t.Errorf("expected User-Agent sre-toolkit/1.0, got %s", ua)
	}
	if cv := receivedHeaders.Get("X-Custom"); cv != "my-value" {
		t.Errorf("expected X-Custom my-value, got %s", cv)
	}
}

func TestWebhookNotifier_NotifyError(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	n, _ := NewWebhookNotifier("err-hook", server.URL, nil, nil)
	n.httpClient = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	err := n.Notify(Event{Type: EventBudgetAlert})
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
}

func TestWebhookNotifier_NotifySkipsUnsupported(t *testing.T) {
	n, _ := NewWebhookNotifier("skip", "https://example.com/hook", nil,
		[]string{string(EventIncidentCreated)})

	// Notify with unsupported event should return nil without making a request
	if err := n.Notify(Event{Type: EventBudgetAlert}); err != nil {
		t.Fatalf("expected nil for unsupported event, got: %v", err)
	}
}
