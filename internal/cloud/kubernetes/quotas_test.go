package kubernetes

import (
	"testing"
)

func TestNewClient_DefaultKubeconfig(t *testing.T) {
	client, err := NewClient("", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.kubeconfig == "" {
		t.Error("expected default kubeconfig path to be set")
	}
}

func TestNewClient_CustomConfig(t *testing.T) {
	client, err := NewClient("/custom/kubeconfig", "staging")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.kubeconfig != "/custom/kubeconfig" {
		t.Errorf("expected /custom/kubeconfig, got %q", client.kubeconfig)
	}
	if client.context != "staging" {
		t.Errorf("expected context staging, got %q", client.context)
	}
}

func TestParseQuantity(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		// Plain numbers
		{"0", 0},
		{"1", 1},
		{"100", 100},
		{"3.5", 3.5},

		// Binary suffixes
		{"1Ki", 1024},
		{"2Ki", 2048},
		{"1Mi", 1024 * 1024},
		{"512Mi", 512 * 1024 * 1024},
		{"1Gi", 1024 * 1024 * 1024},
		{"2Gi", 2 * 1024 * 1024 * 1024},
		{"1Ti", 1024 * 1024 * 1024 * 1024},

		// Decimal suffixes
		{"1k", 1000},
		{"1M", 1000000},
		{"1G", 1000000000},

		// Millicores
		{"500m", 0.5},
		{"100m", 0.1},
		{"1000m", 1.0},
		{"250m", 0.25},

		// Edge cases
		{"", 0},
		{"  ", 0},
		{"  1  ", 1},          // trimmed
		{"invalid", 0},        // non-numeric
		{"10x", 0},            // unknown suffix
	}

	for _, tt := range tests {
		result := parseQuantity(tt.input)
		if diff := result - tt.expected; diff > 0.001 || diff < -0.001 {
			t.Errorf("parseQuantity(%q) = %f, want %f", tt.input, result, tt.expected)
		}
	}
}

func TestParseResourceQuotas(t *testing.T) {
	input := `{
		"items": [
			{
				"metadata": {
					"name": "compute-resources",
					"namespace": "production"
				},
				"status": {
					"hard": {
						"cpu": "10",
						"memory": "16Gi",
						"pods": "50"
					},
					"used": {
						"cpu": "4",
						"memory": "8Gi",
						"pods": "25"
					}
				}
			},
			{
				"metadata": {
					"name": "object-counts",
					"namespace": "staging"
				},
				"status": {
					"hard": {
						"configmaps": "100",
						"services": "20"
					},
					"used": {
						"configmaps": "15",
						"services": "5"
					}
				}
			}
		]
	}`

	results, err := parseResourceQuotas([]byte(input))
	if err != nil {
		t.Fatalf("parseResourceQuotas: %v", err)
	}

	if len(results) != 5 {
		t.Fatalf("expected 5 results, got %d", len(results))
	}

	// Build lookup map by namespace+resource
	lookup := make(map[string]QuotaResult)
	for _, r := range results {
		lookup[r.Namespace+"/"+r.Resource] = r
	}

	// Verify production/cpu
	if cpu, ok := lookup["production/cpu"]; ok {
		if cpu.Hard != 10 {
			t.Errorf("expected hard=10, got %.0f", cpu.Hard)
		}
		if cpu.Used != 4 {
			t.Errorf("expected used=4, got %.0f", cpu.Used)
		}
		if cpu.UsagePct != 40 {
			t.Errorf("expected 40%% usage, got %.0f%%", cpu.UsagePct)
		}
	} else {
		t.Error("production/cpu not found")
	}

	// Verify production/memory (binary suffix)
	if mem, ok := lookup["production/memory"]; ok {
		expectedHard := 16.0 * 1024 * 1024 * 1024
		if diff := mem.Hard - expectedHard; diff > 1 || diff < -1 {
			t.Errorf("expected hard=%.0f, got %.0f", expectedHard, mem.Hard)
		}
	} else {
		t.Error("production/memory not found")
	}

	// Verify staging/services
	if svc, ok := lookup["staging/services"]; ok {
		if svc.Hard != 20 {
			t.Errorf("expected hard=20, got %.0f", svc.Hard)
		}
		if svc.Used != 5 {
			t.Errorf("expected used=5, got %.0f", svc.Used)
		}
		if svc.UsagePct != 25 {
			t.Errorf("expected 25%% usage, got %.0f%%", svc.UsagePct)
		}
	} else {
		t.Error("staging/services not found")
	}
}

func TestParseResourceQuotas_Empty(t *testing.T) {
	input := `{"items": []}`
	results, err := parseResourceQuotas([]byte(input))
	if err != nil {
		t.Fatalf("parseResourceQuotas: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestParseResourceQuotas_InvalidJSON(t *testing.T) {
	_, err := parseResourceQuotas([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestParseResourceQuotas_ZeroHard(t *testing.T) {
	input := `{
		"items": [{
			"metadata": {"name": "test", "namespace": "default"},
			"status": {
				"hard": {"cpu": "0"},
				"used": {"cpu": "0"}
			}
		}]
	}`

	results, err := parseResourceQuotas([]byte(input))
	if err != nil {
		t.Fatalf("parseResourceQuotas: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].UsagePct != -1 {
		t.Errorf("expected -1 usage pct for zero hard limit, got %.1f", results[0].UsagePct)
	}
}

func TestKubectlArgs(t *testing.T) {
	tests := []struct {
		kubeconfig string
		context    string
		args       []string
		wantLen    int
	}{
		{"", "", []string{"get", "pods"}, 2},
		{"/path/config", "", []string{"get", "pods"}, 4},
		{"", "staging", []string{"get", "pods"}, 4},
		{"/path/config", "staging", []string{"get", "pods"}, 6},
	}

	for _, tt := range tests {
		client := &Client{kubeconfig: tt.kubeconfig, context: tt.context}
		result := client.kubectlArgs(tt.args...)
		if len(result) != tt.wantLen {
			t.Errorf("kubectlArgs(%q, %q, %v) = %d args, want %d", tt.kubeconfig, tt.context, tt.args, len(result), tt.wantLen)
		}
	}
}
