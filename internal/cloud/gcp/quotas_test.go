package gcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/api/option"
)

// gcpRegionResponse mirrors the Compute v1 regions.get JSON shape for testing.
type gcpRegionResponse struct {
	Name   string     `json:"name"`
	Status string     `json:"status"`
	Quotas []gcpQuota `json:"quotas"`
}

type gcpQuota struct {
	Metric string  `json:"metric"`
	Limit  float64 `json:"limit"`
	Usage  float64 `json:"usage"`
}

func TestNewClient_RequiresProject(t *testing.T) {
	_, err := NewClient("", "us-central1")
	if err == nil {
		t.Fatal("expected error for empty project ID")
	}
}

func TestNewClient_DefaultRegion(t *testing.T) {
	// We can't actually create the client without credentials,
	// but we can verify the project/region logic by using a fake endpoint.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(gcpRegionResponse{Name: "us-central1", Status: "UP"})
	}))
	defer srv.Close()

	client, err := NewClient("my-project", "", option.WithEndpoint(srv.URL), option.WithoutAuthentication())
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.region != "us-central1" {
		t.Errorf("expected default region us-central1, got %q", client.region)
	}
}

func TestDefaultServices(t *testing.T) {
	services := DefaultServices()
	if len(services) != 8 {
		t.Errorf("expected 8 default services, got %d", len(services))
	}

	expected := map[string]bool{
		"compute.googleapis.com":        false,
		"container.googleapis.com":      false,
		"sqladmin.googleapis.com":       false,
		"storage.googleapis.com":        false,
		"iam.googleapis.com":            false,
		"cloudfunctions.googleapis.com": false,
		"run.googleapis.com":            false,
		"pubsub.googleapis.com":         false,
	}
	for _, svc := range services {
		if _, ok := expected[svc.Service]; ok {
			expected[svc.Service] = true
		}
	}
	for svc, found := range expected {
		if !found {
			t.Errorf("expected service %s not found", svc)
		}
	}
}

func TestCheckQuotas(t *testing.T) {
	resp := gcpRegionResponse{
		Name:   "us-central1",
		Status: "UP",
		Quotas: []gcpQuota{
			{Metric: "CPUS", Limit: 24, Usage: 8},
			{Metric: "DISKS_TOTAL_GB", Limit: 10240, Usage: 500},
			{Metric: "IN_USE_ADDRESSES", Limit: 23, Usage: 3},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	client, err := NewClient("my-project", "us-central1", option.WithEndpoint(srv.URL), option.WithoutAuthentication())
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	results, err := client.CheckQuotas(context.Background())
	if err != nil {
		t.Fatalf("CheckQuotas: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	// Verify CPUS quota
	if results[0].QuotaName != "CPUS" {
		t.Errorf("expected CPUS, got %q", results[0].QuotaName)
	}
	if results[0].Limit != 24 {
		t.Errorf("expected limit 24, got %.0f", results[0].Limit)
	}
	if results[0].CurrentUsage != 8 {
		t.Errorf("expected usage 8, got %.0f", results[0].CurrentUsage)
	}
	expectedPct := (8.0 / 24.0) * 100
	if diff := results[0].UsagePct - expectedPct; diff > 0.01 || diff < -0.01 {
		t.Errorf("expected usage ~%.1f%%, got %.1f%%", expectedPct, results[0].UsagePct)
	}
	if results[0].Service != "compute.googleapis.com" {
		t.Errorf("expected service compute.googleapis.com, got %q", results[0].Service)
	}
	if results[0].Region != "us-central1" {
		t.Errorf("expected region us-central1, got %q", results[0].Region)
	}
}

func TestCheckService_Compute(t *testing.T) {
	resp := gcpRegionResponse{
		Name:   "us-east1",
		Status: "UP",
		Quotas: []gcpQuota{
			{Metric: "CPUS", Limit: 100, Usage: 50},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	client, err := NewClient("my-project", "us-east1", option.WithEndpoint(srv.URL), option.WithoutAuthentication())
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	results, err := client.CheckService(context.Background(), "compute.googleapis.com")
	if err != nil {
		t.Fatalf("CheckService: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestCheckService_Unsupported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(gcpRegionResponse{})
	}))
	defer srv.Close()

	client, err := NewClient("my-project", "us-central1", option.WithEndpoint(srv.URL), option.WithoutAuthentication())
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.CheckService(context.Background(), "bigquery.googleapis.com")
	if err == nil {
		t.Error("expected error for unsupported service")
	}
}

func TestCheckQuotas_ZeroLimit(t *testing.T) {
	resp := gcpRegionResponse{
		Name:   "us-central1",
		Status: "UP",
		Quotas: []gcpQuota{
			{Metric: "PREEMPTIBLE_CPUS", Limit: 0, Usage: 0},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	client, err := NewClient("my-project", "us-central1", option.WithEndpoint(srv.URL), option.WithoutAuthentication())
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	results, err := client.CheckQuotas(context.Background())
	if err != nil {
		t.Fatalf("CheckQuotas: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].UsagePct != -1 {
		t.Errorf("expected -1 usage pct for zero limit, got %.1f", results[0].UsagePct)
	}
}
