package prometheus

import (
	"context"
	"encoding/json"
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
// NewClient / Auth
// =============================================================================

func TestNewClient(t *testing.T) {
	c := NewClient("http://localhost:9090", 10*time.Second)
	if c.baseURL != "http://localhost:9090" {
		t.Errorf("baseURL: %q", c.baseURL)
	}
	if c.httpClient.Timeout != 10*time.Second {
		t.Errorf("timeout: %v", c.httpClient.Timeout)
	}
}

func TestWithBasicAuth(t *testing.T) {
	c := NewClient("http://localhost:9090", 5*time.Second).
		WithBasicAuth("admin", "secret")
	if c.username != "admin" || c.password != "secret" {
		t.Errorf("auth: %q / %q", c.username, c.password)
	}
}

func TestWithBearerToken(t *testing.T) {
	c := NewClient("http://localhost:9090", 5*time.Second).
		WithBearerToken("tok123")
	if c.token != "tok123" {
		t.Errorf("token: %q", c.token)
	}
}

// =============================================================================
// Query
// =============================================================================

func TestQuery_Success(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("query") != "up{job='api'}" {
			t.Errorf("unexpected query param: %s", r.URL.Query().Get("query"))
		}
		resp := QueryResponse{
			Status: "success",
			Data: QueryData{
				ResultType: "vector",
				Result: []QueryResult{
					{
						Metric: map[string]string{"instance": "localhost:9090"},
						Value:  []interface{}{1234567890.0, "1"},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	resp, err := c.Query(context.Background(), "up{job='api'}")
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if resp.Status != "success" {
		t.Errorf("status: %q", resp.Status)
	}
	if len(resp.Data.Result) != 1 {
		t.Fatalf("expected 1 result, got %d", len(resp.Data.Result))
	}
	if resp.Data.Result[0].Metric["instance"] != "localhost:9090" {
		t.Errorf("metric: %v", resp.Data.Result[0].Metric)
	}
}

func TestQuery_ServerError(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	_, err := c.Query(context.Background(), "up")
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error should mention status code: %v", err)
	}
}

func TestQuery_BasicAuth(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "secret" {
			t.Errorf("basic auth missing or wrong: %q/%q/%v", user, pass, ok)
		}
		resp := QueryResponse{Status: "success", Data: QueryData{ResultType: "vector"}}
		json.NewEncoder(w).Encode(resp)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second).WithBasicAuth("admin", "secret")
	_, err := c.Query(context.Background(), "up")
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
}

func TestQuery_BearerToken(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer mytoken" {
			t.Errorf("bearer token: %q", auth)
		}
		resp := QueryResponse{Status: "success", Data: QueryData{ResultType: "vector"}}
		json.NewEncoder(w).Encode(resp)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second).WithBearerToken("mytoken")
	_, err := c.Query(context.Background(), "up")
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
}

// =============================================================================
// QueryRange
// =============================================================================

func TestQueryRange(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query_range" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("query") == "" {
			t.Error("missing query param")
		}
		if q.Get("start") == "" || q.Get("end") == "" || q.Get("step") == "" {
			t.Error("missing range params")
		}
		resp := QueryResponse{
			Status: "success",
			Data: QueryData{
				ResultType: "matrix",
				Result: []QueryResult{
					{
						Metric: map[string]string{"__name__": "up"},
						Values: [][]interface{}{
							{1234567890.0, "1"},
							{1234567900.0, "1"},
						},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	start := time.Now().Add(-1 * time.Hour)
	end := time.Now()
	resp, err := c.QueryRange(context.Background(), "rate(requests[5m])", start, end, 15*time.Second)
	if err != nil {
		t.Fatalf("QueryRange: %v", err)
	}
	if resp.Data.ResultType != "matrix" {
		t.Errorf("resultType: %q", resp.Data.ResultType)
	}
}

// =============================================================================
// QueryScalar
// =============================================================================

func TestQueryScalar_Success(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		resp := QueryResponse{
			Status: "success",
			Data: QueryData{
				ResultType: "vector",
				Result: []QueryResult{
					{
						Metric: map[string]string{},
						Value:  []interface{}{1234567890.0, "99.95"},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	val, err := c.QueryScalar(context.Background(), "sli_value")
	if err != nil {
		t.Fatalf("QueryScalar: %v", err)
	}
	if val != 99.95 {
		t.Errorf("value: %v, want 99.95", val)
	}
}

func TestQueryScalar_NoData(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		resp := QueryResponse{
			Status: "success",
			Data:   QueryData{ResultType: "vector", Result: []QueryResult{}},
		}
		json.NewEncoder(w).Encode(resp)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	_, err := c.QueryScalar(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for empty result")
	}
}

func TestQueryScalar_QueryFailed(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		resp := QueryResponse{
			Status: "error",
			Error:  "bad query",
		}
		json.NewEncoder(w).Encode(resp)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	_, err := c.QueryScalar(context.Background(), "bad(")
	if err == nil {
		t.Fatal("expected error for failed query")
	}
	if !strings.Contains(err.Error(), "bad query") {
		t.Errorf("error: %v", err)
	}
}

// =============================================================================
// HealthCheck
// =============================================================================

func TestHealthCheck_Healthy(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/-/healthy" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Prometheus is Healthy.\n"))
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	if err := c.HealthCheck(context.Background()); err != nil {
		t.Fatalf("HealthCheck: %v", err)
	}
}

func TestHealthCheck_Unhealthy(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 5*time.Second)
	err := c.HealthCheck(context.Background())
	if err == nil {
		t.Fatal("expected error for unhealthy response")
	}
	if !strings.Contains(err.Error(), "unhealthy") {
		t.Errorf("error: %v", err)
	}
}

func TestHealthCheck_ConnectionRefused(t *testing.T) {
	c := NewClient("http://localhost:1", 1*time.Second)
	err := c.HealthCheck(context.Background())
	if err == nil {
		t.Fatal("expected error for refused connection")
	}
}

// =============================================================================
// Context Cancellation
// =============================================================================

func TestQuery_ContextCancelled(t *testing.T) {
	srv := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
	})
	defer srv.Close()

	c := NewClient(srv.URL, 10*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := c.Query(ctx, "up")
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}
