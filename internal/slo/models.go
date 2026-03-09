package slo

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"gopkg.in/yaml.v3"
)

// DefinitionsFile represents a YAML file containing SLO definitions.
type DefinitionsFile struct {
	SLOs []models.SLODefinition `yaml:"slos"`
}

// LoadDefinitions reads all SLO definitions from a directory.
func LoadDefinitions(dir string) ([]models.SLODefinition, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading SLO definitions directory: %w", err)
	}

	var allSLOs []models.SLODefinition
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := filepath.Ext(entry.Name())
		if ext != ".yaml" && ext != ".yml" {
			continue
		}

		filePath := filepath.Join(dir, entry.Name())
		slos, err := loadDefinitionsFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("loading %s: %w", entry.Name(), err)
		}
		allSLOs = append(allSLOs, slos...)
	}

	return allSLOs, nil
}

func loadDefinitionsFile(path string) ([]models.SLODefinition, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- path from config-defined SLO definitions directory
	if err != nil {
		return nil, err
	}

	var file DefinitionsFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing YAML: %w", err)
	}

	return file.SLOs, nil
}

// ValidateDefinition checks an SLO definition for errors.
func ValidateDefinition(slo models.SLODefinition) []string {
	var errors []string

	if slo.Name == "" {
		errors = append(errors, "name is required")
	}
	if slo.Service == "" {
		errors = append(errors, "service is required")
	}
	if slo.Target <= 0 || slo.Target > 100 {
		errors = append(errors, fmt.Sprintf("target must be between 0 and 100, got %.2f", slo.Target))
	}
	if slo.Window == "" {
		errors = append(errors, "window is required")
	} else if _, err := ParseWindow(slo.Window); err != nil {
		errors = append(errors, fmt.Sprintf("invalid window: %s", err))
	}
	if slo.SLI.Type == "" {
		errors = append(errors, "sli.type is required")
	}
	if slo.SLI.GoodQuery == "" {
		errors = append(errors, "sli.good_query is required")
	}
	if slo.SLI.TotalQuery == "" {
		errors = append(errors, "sli.total_query is required")
	}

	return errors
}
