package terraform

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestParseLocalState(t *testing.T) {
	// Create a minimal terraform state file for testing
	state := tfState{
		Version: 4,
		Serial:  1,
		Resources: []tfStateResource{
			{
				Mode:     "managed",
				Type:     "aws_instance",
				Name:     "web",
				Provider: `registry.terraform.io/hashicorp/aws`,
				Instances: []tfStateInstance{
					{Attributes: json.RawMessage(`{"id":"i-123","instance_type":"t3.micro"}`)},
				},
			},
			{
				Mode:     "managed",
				Type:     "aws_s3_bucket",
				Name:     "data",
				Provider: `registry.terraform.io/hashicorp/aws`,
				Module:   "module.storage",
				Instances: []tfStateInstance{
					{Attributes: json.RawMessage(`{"id":"my-bucket","bucket":"my-bucket"}`)},
				},
			},
			{
				Mode:     "data",
				Type:     "aws_ami",
				Name:     "ubuntu",
				Provider: `registry.terraform.io/hashicorp/aws`,
				Instances: []tfStateInstance{
					{Attributes: json.RawMessage(`{"id":"ami-123"}`)},
				},
			},
		},
	}

	dir := t.TempDir()
	stateFile := filepath.Join(dir, "terraform.tfstate")
	data, _ := json.Marshal(state)
	if err := os.WriteFile(stateFile, data, 0600); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewStateManager(BackendLocal, dir)
	if err != nil {
		t.Fatal(err)
	}

	summary, err := mgr.ParseState()
	if err != nil {
		t.Fatalf("ParseState: %v", err)
	}

	// Should only have 2 managed resources (data source excluded)
	if summary.ResourceCount != 2 {
		t.Errorf("ResourceCount = %d, want 2", summary.ResourceCount)
	}

	if summary.ProviderCounts["aws"] != 2 {
		t.Errorf("ProviderCounts[aws] = %d, want 2", summary.ProviderCounts["aws"])
	}

	if summary.ModuleCounts["module.storage"] != 1 {
		t.Errorf("ModuleCounts[module.storage] = %d, want 1", summary.ModuleCounts["module.storage"])
	}
}

func TestFindResource(t *testing.T) {
	state := tfState{
		Version: 4,
		Resources: []tfStateResource{
			{Mode: "managed", Type: "aws_instance", Name: "web", Provider: "aws", Instances: []tfStateInstance{{}}},
			{Mode: "managed", Type: "aws_instance", Name: "api", Provider: "aws", Instances: []tfStateInstance{{}}},
			{Mode: "managed", Type: "aws_s3_bucket", Name: "logs", Provider: "aws", Instances: []tfStateInstance{{}}},
		},
	}

	dir := t.TempDir()
	data, _ := json.Marshal(state)
	_ = os.WriteFile(filepath.Join(dir, "terraform.tfstate"), data, 0600)

	mgr, _ := NewStateManager(BackendLocal, dir)
	matches, err := mgr.FindResource("aws_instance")
	if err != nil {
		t.Fatalf("FindResource: %v", err)
	}
	if len(matches) != 2 {
		t.Errorf("FindResource(aws_instance) = %d matches, want 2", len(matches))
	}
}

func TestExtractProvider(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"registry.terraform.io/hashicorp/aws", "aws"},
		{`"registry.terraform.io/hashicorp/google"`, "google"},
		{`provider["registry.terraform.io/hashicorp/aws"]`, "aws"},
		{`provider["registry.terraform.io/hashicorp/google"]`, "google"},
		{"aws", "aws"},
	}

	for _, tt := range tests {
		got := extractProvider(tt.input)
		if got != tt.want {
			t.Errorf("extractProvider(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
