package models

import (
	"testing"
)

func TestValidateSeverity(t *testing.T) {
	tests := []struct {
		input   string
		valid   bool
	}{
		{"P1", true},
		{"P2", true},
		{"P3", true},
		{"P4", true},
		{"p1", false},  // case-sensitive
		{"P5", false},
		{"", false},
		{"critical", false},
		{"<script>alert(1)</script>", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := ValidateSeverity(tt.input)
			if tt.valid && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
			if !tt.valid && err == nil {
				t.Errorf("expected error for %q, got nil", tt.input)
			}
		})
	}
}

func TestValidateIncidentStatus(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"open", true},
		{"investigating", true},
		{"mitigated", true},
		{"resolved", true},
		{"closed", false},
		{"", false},
		{"OPEN", false},
		{"'; DROP TABLE--", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := ValidateIncidentStatus(tt.input)
			if tt.valid && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
			if !tt.valid && err == nil {
				t.Errorf("expected error for %q, got nil", tt.input)
			}
		})
	}
}

func TestValidateAutomationPotential(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"none", true},
		{"partial", true},
		{"full", true},
		{"", false},
		{"auto", false},
		{"high", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := ValidateAutomationPotential(tt.input)
			if tt.valid && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
			if !tt.valid && err == nil {
				t.Errorf("expected error for %q, got nil", tt.input)
			}
		})
	}
}
