package aws

import "testing"

func TestFormatUsage(t *testing.T) {
	tests := []struct {
		pct      float64
		contains string
	}{
		{-1, "N/A"},
		{95, "95.0%"},
		{50, "50.0%"},
		{25, "25.0%"},
	}

	for _, tt := range tests {
		result := FormatUsage(tt.pct)
		if result == "" {
			t.Errorf("FormatUsage(%.1f) returned empty string", tt.pct)
		}
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		val      float64
		expected string
	}{
		{5, "5"},
		{1500, "1.5K"},
		{2000000, "2.0M"},
		{100, "100"},
	}

	for _, tt := range tests {
		result := FormatValue(tt.val)
		if result != tt.expected {
			t.Errorf("FormatValue(%.0f) = %q, want %q", tt.val, result, tt.expected)
		}
	}
}

func TestFormatUsageValue(t *testing.T) {
	// Negative value should show N/A
	result := FormatUsageValue(-1)
	if result == "" {
		t.Error("FormatUsageValue(-1) returned empty string")
	}

	// Positive value should format like FormatValue
	result = FormatUsageValue(1500)
	if result != "1.5K" {
		t.Errorf("FormatUsageValue(1500) = %q, want %q", result, "1.5K")
	}
}

func TestFormatAdjustable(t *testing.T) {
	yes := FormatAdjustable(true)
	if yes == "" {
		t.Error("FormatAdjustable(true) returned empty string")
	}

	no := FormatAdjustable(false)
	if no == "" {
		t.Error("FormatAdjustable(false) returned empty string")
	}
}

func TestUsageBar(t *testing.T) {
	// Unknown usage
	bar := UsageBar(-1)
	if bar == "" {
		t.Error("UsageBar(-1) returned empty string")
	}

	// Known usage
	bar = UsageBar(75)
	if bar == "" {
		t.Error("UsageBar(75) returned empty string")
	}
}
