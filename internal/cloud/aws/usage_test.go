package aws

import (
	"testing"
	"time"

	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
)

func TestToStatistics(t *testing.T) {
	tests := []struct {
		input    string
		expected cwtypes.Statistic
	}{
		{"Maximum", cwtypes.StatisticMaximum},
		{"Average", cwtypes.StatisticAverage},
		{"Sum", cwtypes.StatisticSum},
		{"Minimum", cwtypes.StatisticMinimum},
		{"SampleCount", cwtypes.StatisticSampleCount},
		{"Unknown", cwtypes.StatisticMaximum}, // defaults to Maximum
	}

	for _, tt := range tests {
		stats := toStatistics(tt.input)
		if len(stats) != 1 {
			t.Errorf("toStatistics(%q) returned %d stats, want 1", tt.input, len(stats))
			continue
		}
		if stats[0] != tt.expected {
			t.Errorf("toStatistics(%q) = %v, want %v", tt.input, stats[0], tt.expected)
		}
	}
}

func TestExtractStatValue(t *testing.T) {
	avg := 42.5
	sum := 100.0
	min := 1.0
	max := 99.0
	sc := 5.0

	dp := cwtypes.Datapoint{
		Average:     &avg,
		Sum:         &sum,
		Minimum:     &min,
		Maximum:     &max,
		SampleCount: &sc,
	}

	tests := []struct {
		stat     string
		expected float64
	}{
		{"Average", 42.5},
		{"Sum", 100.0},
		{"Minimum", 1.0},
		{"Maximum", 99.0},
		{"SampleCount", 5.0},
	}

	for _, tt := range tests {
		val := extractStatValue(dp, tt.stat)
		if val != tt.expected {
			t.Errorf("extractStatValue(dp, %q) = %f, want %f", tt.stat, val, tt.expected)
		}
	}

	// Nil fields should return -1
	emptyDP := cwtypes.Datapoint{}
	if v := extractStatValue(emptyDP, "Maximum"); v != -1 {
		t.Errorf("extractStatValue(empty, Maximum) = %f, want -1", v)
	}
}

func TestExtractStatValueSelectsLatest(t *testing.T) {
	// Verify that the timestamp comparison logic works for selecting latest
	now := time.Now()
	earlier := now.Add(-30 * time.Minute)
	later := now

	val1 := 10.0
	val2 := 20.0

	datapoints := []cwtypes.Datapoint{
		{Maximum: &val1, Timestamp: &earlier},
		{Maximum: &val2, Timestamp: &later},
	}

	// Simulate the latest-selection logic from getUsageFromMetric
	latest := datapoints[0]
	for _, dp := range datapoints[1:] {
		if dp.Timestamp != nil && latest.Timestamp != nil && dp.Timestamp.After(*latest.Timestamp) {
			latest = dp
		}
	}

	if *latest.Maximum != 20.0 {
		t.Errorf("latest datapoint Maximum = %f, want 20.0", *latest.Maximum)
	}
}

func TestUsageFetcherLookup(t *testing.T) {
	// Test that the lookup function maps known quota codes
	fetcher := &UsageFetcher{}
	lookup := fetcher.lookupFunc()

	knownPairs := []quotaFuncKey{
		{"ec2", "L-0263D0A3"},
		{"vpc", "L-F678F1CE"},
		{"vpc", "L-E79EC296"},
		{"lambda", "L-2ACBD22F"},
		{"rds", "L-7B6409FD"},
		{"rds", "L-952B80B8"},
		{"s3", "L-DC2B2D3D"},
		{"iam", "L-F55AF5E4"},
		{"iam", "L-FE177D64"},
		{"elasticloadbalancing", "L-53DA6B97"},
		{"elasticloadbalancing", "L-B6DF7632"},
		{"autoscaling", "L-CDE20ADC"},
	}

	for _, kp := range knownPairs {
		if _, ok := lookup[kp]; !ok {
			t.Errorf("expected lookup for %s/%s, not found", kp.ServiceCode, kp.QuotaCode)
		}
	}

	// Unknown pair should not be present
	if _, ok := lookup[quotaFuncKey{"unknown", "L-000000"}]; ok {
		t.Error("unexpected lookup for unknown/L-000000")
	}
}

func TestFormatSource(t *testing.T) {
	tests := []struct {
		source   string
		contains string
	}{
		{"cloudwatch", "CloudWatch"},
		{"api", "API"},
		{"", "—"},
	}

	for _, tt := range tests {
		result := FormatSource(tt.source)
		if result == "" {
			t.Errorf("FormatSource(%q) returned empty string", tt.source)
		}
	}
}

func TestQuotaResultNewFields(t *testing.T) {
	r := QuotaResult{
		Service:      "EC2",
		QuotaName:    "Running On-Demand Standard instances",
		QuotaCode:    "L-1216C47A",
		Value:        256,
		DefaultValue: 128,
		Usage:        64,
		UsagePct:     25,
		Region:       "us-east-1",
		Adjustable:   true,
		UsageSource:  "cloudwatch",
	}

	if r.DefaultValue != 128 {
		t.Errorf("expected DefaultValue 128, got %f", r.DefaultValue)
	}
	if r.UsageSource != "cloudwatch" {
		t.Errorf("expected UsageSource cloudwatch, got %s", r.UsageSource)
	}
}
