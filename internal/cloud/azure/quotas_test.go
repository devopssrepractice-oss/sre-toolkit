package azure

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
)

// mockCredential implements azcore.TokenCredential for testing.
type mockCredential struct{}

func (m *mockCredential) GetToken(_ context.Context, _ policy.TokenRequestOptions) (azcore.AccessToken, error) {
	return azcore.AccessToken{
		Token:     "mock-token",
		ExpiresOn: time.Now().Add(time.Hour),
	}, nil
}

func TestNewClient_RequiresSubscriptionID(t *testing.T) {
	_, err := NewClient("", "tenant-123")
	if err == nil {
		t.Fatal("expected error for empty subscription ID")
	}
}

func TestDefaultServices(t *testing.T) {
	services := DefaultServices()
	if len(services) != 8 {
		t.Errorf("expected 8 default services, got %d", len(services))
	}

	// Verify expected providers are present
	expected := map[string]bool{
		"Microsoft.Compute":          false,
		"Microsoft.Network":          false,
		"Microsoft.Storage":          false,
		"Microsoft.Sql":              false,
		"Microsoft.ContainerService": false,
		"Microsoft.KeyVault":         false,
		"Microsoft.Web":              false,
		"Microsoft.Cache":            false,
	}
	for _, svc := range services {
		if _, ok := expected[svc.Provider]; ok {
			expected[svc.Provider] = true
		}
	}
	for provider, found := range expected {
		if !found {
			t.Errorf("expected provider %s not found", provider)
		}
	}
}

func TestCheckQuotas(t *testing.T) {
	computeResp := azureUsageResponse{
		Value: []azureUsageEntry{
			{
				Name:         azureUsageName{Value: "cores", LocalizedValue: "Total Regional vCPUs"},
				CurrentValue: 8,
				Limit:        100,
				Unit:         "Count",
			},
			{
				Name:         azureUsageName{Value: "virtualMachines", LocalizedValue: "Virtual Machines"},
				CurrentValue: 4,
				Limit:        25000,
				Unit:         "Count",
			},
		},
	}
	networkResp := azureUsageResponse{
		Value: []azureUsageEntry{
			{
				Name:         azureUsageName{Value: "PublicIPAddresses", LocalizedValue: "Public IP Addresses"},
				CurrentValue: 3,
				Limit:        1000,
				Unit:         "Count",
			},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/subscriptions/sub-123/providers/Microsoft.Compute/locations/eastus/usages", func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "Bearer mock-token" {
			t.Errorf("expected Bearer mock-token, got %q", auth)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(computeResp)
	})
	mux.HandleFunc("/subscriptions/sub-123/providers/Microsoft.Network/locations/eastus/usages", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(networkResp)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newTestClient("sub-123", &mockCredential{}, srv.Client(), srv.URL)
	results, err := client.CheckQuotas(context.Background(), "eastus")
	if err != nil {
		t.Fatalf("CheckQuotas: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	// Verify compute results
	if results[0].QuotaName != "Total Regional vCPUs" {
		t.Errorf("expected 'Total Regional vCPUs', got %q", results[0].QuotaName)
	}
	if results[0].UsagePct != 8.0 {
		t.Errorf("expected 8.0%% usage, got %.1f%%", results[0].UsagePct)
	}
	if results[0].Service != "Microsoft.Compute" {
		t.Errorf("expected service Microsoft.Compute, got %q", results[0].Service)
	}

	// Verify network result
	if results[2].QuotaName != "Public IP Addresses" {
		t.Errorf("expected 'Public IP Addresses', got %q", results[2].QuotaName)
	}
	if results[2].Service != "Microsoft.Network" {
		t.Errorf("expected service Microsoft.Network, got %q", results[2].Service)
	}
}

func TestCheckQuotas_DefaultLocation(t *testing.T) {
	mux := http.NewServeMux()
	var requestedPath string
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(azureUsageResponse{})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newTestClient("sub-123", &mockCredential{}, srv.Client(), srv.URL)
	_, _ = client.CheckQuotas(context.Background(), "")

	if requestedPath == "" {
		t.Fatal("no request was made")
	}
	// When location is empty, should default to "eastus"
	if !contains(requestedPath, "eastus") {
		t.Errorf("expected default location 'eastus' in path, got %q", requestedPath)
	}
}

func TestCheckService(t *testing.T) {
	resp := azureUsageResponse{
		Value: []azureUsageEntry{
			{
				Name:         azureUsageName{Value: "cores", LocalizedValue: "Total Regional vCPUs"},
				CurrentValue: 10,
				Limit:        100,
				Unit:         "Count",
			},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newTestClient("sub-123", &mockCredential{}, srv.Client(), srv.URL)

	results, err := client.CheckService(context.Background(), "Microsoft.Compute", "westus2")
	if err != nil {
		t.Fatalf("CheckService Compute: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}

	// Unsupported provider
	_, err = client.CheckService(context.Background(), "Microsoft.Cosmos", "eastus")
	if err == nil {
		t.Error("expected error for unsupported provider")
	}
}

func TestCheckQuotas_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	client := newTestClient("sub-123", &mockCredential{}, srv.Client(), srv.URL)
	_, err := client.CheckQuotas(context.Background(), "eastus")
	if err == nil {
		t.Fatal("expected error for 403 response")
	}
}

func TestCheckQuotas_ZeroLimit(t *testing.T) {
	resp := azureUsageResponse{
		Value: []azureUsageEntry{
			{
				Name:         azureUsageName{Value: "test", LocalizedValue: "Test Quota"},
				CurrentValue: 0,
				Limit:        0,
				Unit:         "Count",
			},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newTestClient("sub-123", &mockCredential{}, srv.Client(), srv.URL)
	results, err := client.CheckQuotas(context.Background(), "eastus")
	if err != nil {
		t.Fatalf("CheckQuotas: %v", err)
	}

	// With limit=0, usage percentage should be -1 (unavailable)
	for _, r := range results {
		if r.UsagePct != -1 {
			t.Errorf("expected -1 usage pct for zero limit, got %.1f", r.UsagePct)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
