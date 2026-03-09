package terraform

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// StateBackend defines where Terraform state is stored.
type StateBackend string

const (
	BackendLocal StateBackend = "local"
	BackendS3    StateBackend = "s3"
)

// Resource represents a single resource in Terraform state.
type Resource struct {
	Address      string            `json:"address"`
	Type         string            `json:"type"`
	Name         string            `json:"name"`
	Provider     string            `json:"provider"`
	Module       string            `json:"module,omitempty"`
	Attributes   map[string]interface{} `json:"attributes,omitempty"`
}

// DriftResult represents the result of a drift detection check.
type DriftResult struct {
	Resource    Resource  `json:"resource"`
	Status      string    `json:"status"` // in-sync, drifted, deleted, new
	Changes     []string  `json:"changes,omitempty"`
	CheckedAt   time.Time `json:"checked_at"`
}

// StateSummary provides an overview of a Terraform state file.
type StateSummary struct {
	Backend        StateBackend `json:"backend"`
	Path           string       `json:"path"`
	ResourceCount  int          `json:"resource_count"`
	ProviderCounts map[string]int `json:"provider_counts"`
	ModuleCounts   map[string]int `json:"module_counts"`
	Resources      []Resource     `json:"resources"`
	ParsedAt       time.Time      `json:"parsed_at"`
}

// StateManager reads and analyzes Terraform state files.
type StateManager struct {
	backend StateBackend
	path    string
}

// NewStateManager creates a new Terraform state manager.
func NewStateManager(backend StateBackend, path string) (*StateManager, error) {
	if path == "" {
		return nil, fmt.Errorf("terraform state path is required")
	}

	return &StateManager{
		backend: backend,
		path:    path,
	}, nil
}

// ParseState reads and parses a Terraform state file.
func (m *StateManager) ParseState() (*StateSummary, error) {
	switch m.backend {
	case BackendLocal, "":
		return m.parseLocalState()
	case BackendS3:
		return nil, fmt.Errorf("S3 backend: use 'terraform state pull' and pipe to local file first")
	default:
		return nil, fmt.Errorf("unsupported backend: %s", m.backend)
	}
}

// ListResources returns all resources from the state.
func (m *StateManager) ListResources() ([]Resource, error) {
	summary, err := m.ParseState()
	if err != nil {
		return nil, err
	}
	return summary.Resources, nil
}

// FindResource searches for a resource by address pattern.
func (m *StateManager) FindResource(pattern string) ([]Resource, error) {
	resources, err := m.ListResources()
	if err != nil {
		return nil, err
	}

	var matches []Resource
	for _, r := range resources {
		if strings.Contains(r.Address, pattern) {
			matches = append(matches, r)
		}
	}
	return matches, nil
}

type tfState struct {
	Version   int              `json:"version"`
	Serial    int              `json:"serial"`
	Resources []tfStateResource `json:"resources"`
}

type tfStateResource struct {
	Module    string             `json:"module,omitempty"`
	Mode      string             `json:"mode"` // managed, data
	Type      string             `json:"type"`
	Name      string             `json:"name"`
	Provider  string             `json:"provider"`
	Instances []tfStateInstance   `json:"instances"`
}

type tfStateInstance struct {
	Attributes json.RawMessage `json:"attributes"`
}

func (m *StateManager) parseLocalState() (*StateSummary, error) {
	path := m.path
	if !strings.HasSuffix(path, ".tfstate") {
		path = filepath.Join(path, "terraform.tfstate")
	}

	data, err := os.ReadFile(path) // #nosec G304 -- path from user config
	if err != nil {
		return nil, fmt.Errorf("reading state file: %w", err)
	}

	var state tfState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("parsing state file: %w", err)
	}

	summary := &StateSummary{
		Backend:        m.backend,
		Path:           m.path,
		ProviderCounts: make(map[string]int),
		ModuleCounts:   make(map[string]int),
		ParsedAt:       time.Now().UTC(),
	}

	for _, res := range state.Resources {
		if res.Mode != "managed" {
			continue
		}

		addr := res.Type + "." + res.Name
		if res.Module != "" {
			addr = res.Module + "." + addr
		}

		// Extract short provider name
		provider := extractProvider(res.Provider)

		for _, inst := range res.Instances {
			var attrs map[string]interface{}
			if inst.Attributes != nil {
				_ = json.Unmarshal(inst.Attributes, &attrs)
			}

			resource := Resource{
				Address:    addr,
				Type:       res.Type,
				Name:       res.Name,
				Provider:   provider,
				Module:     res.Module,
				Attributes: attrs,
			}
			summary.Resources = append(summary.Resources, resource)
		}

		summary.ProviderCounts[provider]++
		if res.Module != "" {
			summary.ModuleCounts[res.Module]++
		}
	}

	summary.ResourceCount = len(summary.Resources)
	return summary, nil
}

// extractProvider simplifies a Terraform provider string.
// e.g., "provider[\"registry.terraform.io/hashicorp/aws\"]" -> "aws"
func extractProvider(p string) string {
	parts := strings.Split(p, "/")
	if len(parts) > 0 {
		last := parts[len(parts)-1]
		// Remove surrounding quotes, brackets if present
		return strings.Trim(last, `"']`)
	}
	return p
}
