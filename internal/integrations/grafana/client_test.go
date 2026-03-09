package grafana

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer(handler http.HandlerFunc) *httptest.Server {
	return httptest.NewServer(handler)
}

// =============================================================================
// NewClient
// =============================================================================

func TestNewClient(t *testing.T) {
	c := NewClient("http://grafana:3000", "glsa_test_token")
	if c.baseURL != "http://grafana:3000" {
		t.Errorf("baseURL: %q", c.baseURL)
	}
	if c.token != "glsa_test_token" {
		t.Errorf("token: %q", c.token)
	}
}

// =============================================================================
// CreateAnnotation
// =============================================================================

func TestCreateAnnotation_Success(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/annotations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("method: %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content-type: %q", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("auth: %q", r.Header.Get("Authorization"))
		}

		body, _ := io.ReadAll(r.Body)
		var ann Annotation
		if err := json.Unmarshal(body, &ann); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if ann.Text != "test annotation" {
			t.Errorf("text: %q", ann.Text)
		}
		if len(ann.Tags) != 1 || ann.Tags[0] != "test" {
			t.Errorf("tags: %v", ann.Tags)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": 1, "message": "Annotation added"}`))
	})
	defer srv.Close()

	c := NewClient(srv.URL, "test-key")
	err := c.CreateAnnotation(context.Background(), Annotation{
		Text: "test annotation",
		Tags: []string{"test"},
		Time: time.Now().UnixMilli(),
	})
	if err != nil {
		t.Fatalf("CreateAnnotation: %v", err)
	}
}

func TestCreateAnnotation_ServerError(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	})
	defer srv.Close()

	c := NewClient(srv.URL, "bad-key")
	err := c.CreateAnnotation(context.Background(), Annotation{
		Text: "test",
		Tags: []string{},
		Time: time.Now().UnixMilli(),
	})
	if err == nil {
		t.Fatal("expected error for 403 response")
	}
	if !strings.Contains(err.Error(), "403") {
		t.Errorf("error: %v", err)
	}
}

// =============================================================================
// AnnotateIncident
// =============================================================================

func TestAnnotateIncident(t *testing.T) {
	var receivedAnn Annotation
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &receivedAnn)
		w.WriteHeader(http.StatusOK)
	})
	defer srv.Close()

	c := NewClient(srv.URL, "key")
	start := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC)

	err := c.AnnotateIncident(context.Background(), "inc-123", "API Down", "P1", start, &end)
	if err != nil {
		t.Fatalf("AnnotateIncident: %v", err)
	}

	if receivedAnn.Time != start.UnixMilli() {
		t.Errorf("start time: %d", receivedAnn.Time)
	}
	if receivedAnn.TimeEnd != end.UnixMilli() {
		t.Errorf("end time: %d", receivedAnn.TimeEnd)
	}
	if !strings.Contains(receivedAnn.Text, "API Down") {
		t.Errorf("text: %q", receivedAnn.Text)
	}
	if !strings.Contains(receivedAnn.Text, "P1") {
		t.Errorf("text missing severity: %q", receivedAnn.Text)
	}

	// Tags should include incident, severity, and ID
	foundIncident, foundSev, foundID := false, false, false
	for _, tag := range receivedAnn.Tags {
		switch tag {
		case "incident":
			foundIncident = true
		case "P1":
			foundSev = true
		case "inc-123":
			foundID = true
		}
	}
	if !foundIncident || !foundSev || !foundID {
		t.Errorf("tags: %v (incident=%v, severity=%v, id=%v)", receivedAnn.Tags, foundIncident, foundSev, foundID)
	}
}

func TestAnnotateIncident_NoEndTime(t *testing.T) {
	var receivedAnn Annotation
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &receivedAnn)
		w.WriteHeader(http.StatusOK)
	})
	defer srv.Close()

	c := NewClient(srv.URL, "key")
	start := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	err := c.AnnotateIncident(context.Background(), "inc-456", "Latency Spike", "P2", start, nil)
	if err != nil {
		t.Fatalf("AnnotateIncident: %v", err)
	}
	if receivedAnn.TimeEnd != 0 {
		t.Errorf("expected zero TimeEnd for nil end, got %d", receivedAnn.TimeEnd)
	}
}

// =============================================================================
// AnnotateSLOBreach
// =============================================================================

func TestAnnotateSLOBreach(t *testing.T) {
	var receivedAnn Annotation
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &receivedAnn)
		w.WriteHeader(http.StatusOK)
	})
	defer srv.Close()

	c := NewClient(srv.URL, "key")
	err := c.AnnotateSLOBreach(context.Background(), "api-gateway", "availability", 14.4)
	if err != nil {
		t.Fatalf("AnnotateSLOBreach: %v", err)
	}

	if !strings.Contains(receivedAnn.Text, "api-gateway") {
		t.Errorf("text: %q", receivedAnn.Text)
	}
	if !strings.Contains(receivedAnn.Text, "14.4x") {
		t.Errorf("text missing burn rate: %q", receivedAnn.Text)
	}

	foundBreach := false
	for _, tag := range receivedAnn.Tags {
		if tag == "slo-breach" {
			foundBreach = true
		}
	}
	if !foundBreach {
		t.Errorf("tags missing slo-breach: %v", receivedAnn.Tags)
	}
}

// =============================================================================
// HealthCheck
// =============================================================================

func TestHealthCheck_Healthy(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"commit":"abc","database":"ok","version":"10.0"}`))
	})
	defer srv.Close()

	c := NewClient(srv.URL, "key")
	if err := c.HealthCheck(context.Background()); err != nil {
		t.Fatalf("HealthCheck: %v", err)
	}
}

func TestHealthCheck_Unhealthy(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	defer srv.Close()

	c := NewClient(srv.URL, "key")
	err := c.HealthCheck(context.Background())
	if err == nil {
		t.Fatal("expected error for unhealthy Grafana")
	}
}
