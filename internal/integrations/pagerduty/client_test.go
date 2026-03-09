package pagerduty

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_Trigger(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("expected application/json, got %s", ct)
		}

		var event Event
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}

		if event.EventAction != "trigger" {
			t.Errorf("expected trigger action, got %s", event.EventAction)
		}
		if event.RoutingKey != "test-key" {
			t.Errorf("expected routing key test-key, got %s", event.RoutingKey)
		}
		if event.DedupKey != "dedup-123" {
			t.Errorf("expected dedup key dedup-123, got %s", event.DedupKey)
		}
		if event.Payload.Summary != "Test incident" {
			t.Errorf("expected summary 'Test incident', got %s", event.Payload.Summary)
		}
		if event.Payload.Severity != "critical" {
			t.Errorf("expected severity critical, got %s", event.Payload.Severity)
		}

		w.WriteHeader(http.StatusAccepted)
		resp := EventResponse{Status: "success", Message: "Event processed", DedupKey: "dedup-123"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.httpClient = server.Client()
	// Override URL by using the test server - we create a custom sendEvent wrapper
	// For testing, we'll patch the URL via a custom HTTP client transport
	origURL := eventsAPIV2URL
	defer func() { _ = origURL }()

	// Use a transport that redirects to our test server
	client.httpClient.Transport = &rewriteTransport{
		base:    http.DefaultTransport,
		testURL: server.URL,
	}

	resp, err := client.Trigger(context.Background(), "Test incident", "sre-toolkit", SeverityCritical, "dedup-123", map[string]interface{}{
		"service": "api-gateway",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != "success" {
		t.Errorf("expected success status, got %s", resp.Status)
	}
	if resp.DedupKey != "dedup-123" {
		t.Errorf("expected dedup key dedup-123, got %s", resp.DedupKey)
	}
}

func TestClient_Acknowledge(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var event Event
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		if event.EventAction != "acknowledge" {
			t.Errorf("expected acknowledge action, got %s", event.EventAction)
		}
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(EventResponse{Status: "success", DedupKey: event.DedupKey})
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.httpClient.Transport = &rewriteTransport{base: http.DefaultTransport, testURL: server.URL}

	resp, err := client.Acknowledge(context.Background(), "dedup-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != "success" {
		t.Errorf("expected success, got %s", resp.Status)
	}
}

func TestClient_Resolve(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var event Event
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		if event.EventAction != "resolve" {
			t.Errorf("expected resolve action, got %s", event.EventAction)
		}
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(EventResponse{Status: "success", DedupKey: event.DedupKey})
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.httpClient.Transport = &rewriteTransport{base: http.DefaultTransport, testURL: server.URL}

	resp, err := client.Resolve(context.Background(), "dedup-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != "success" {
		t.Errorf("expected success, got %s", resp.Status)
	}
}

func TestClient_ErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"status":"invalid","message":"Invalid routing key"}`))
	}))
	defer server.Close()

	client := NewClient("bad-key")
	client.httpClient.Transport = &rewriteTransport{base: http.DefaultTransport, testURL: server.URL}

	_, err := client.Trigger(context.Background(), "Test", "src", SeverityWarning, "", nil)
	if err == nil {
		t.Fatal("expected error for bad response")
	}
}

// rewriteTransport redirects all requests to the test server URL.
type rewriteTransport struct {
	base    http.RoundTripper
	testURL string
}

func (t *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = "http"
	req.URL.Host = t.testURL[len("http://"):]
	return t.base.RoundTrip(req)
}
