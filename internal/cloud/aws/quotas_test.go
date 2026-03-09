package aws

import (
	"testing"
)

func TestDefaultServices(t *testing.T) {
	services := DefaultServices()

	if len(services) != 10 {
		t.Errorf("expected 10 default services, got %d", len(services))
	}

	// Verify each service has a code, name, and at least one quota
	for _, svc := range services {
		if svc.ServiceCode == "" {
			t.Error("service has empty service code")
		}
		if svc.ServiceName == "" {
			t.Errorf("service %s has empty service name", svc.ServiceCode)
		}
		if len(svc.QuotaCodes) == 0 {
			t.Errorf("service %s has no quota codes", svc.ServiceCode)
		}
	}

	// Verify expected services are present
	expectedCodes := map[string]bool{
		"ec2": false, "vpc": false, "elasticloadbalancing": false,
		"ebs": false, "lambda": false, "rds": false, "s3": false,
		"iam": false, "autoscaling": false, "monitoring": false,
	}
	for _, svc := range services {
		if _, ok := expectedCodes[svc.ServiceCode]; ok {
			expectedCodes[svc.ServiceCode] = true
		}
	}
	for code, found := range expectedCodes {
		if !found {
			t.Errorf("expected service %s not found in defaults", code)
		}
	}
}

func TestFilterByService(t *testing.T) {
	results := []QuotaResult{
		{Service: "EC2", QuotaName: "Instances"},
		{Service: "Lambda", QuotaName: "Concurrent Executions"},
		{Service: "EC2", QuotaName: "EIPs"},
	}

	filtered := FilterByService(results, "EC2")
	if len(filtered) != 2 {
		t.Errorf("expected 2 EC2 results, got %d", len(filtered))
	}

	filtered = FilterByService(results, "Lambda")
	if len(filtered) != 1 {
		t.Errorf("expected 1 Lambda result, got %d", len(filtered))
	}

	filtered = FilterByService(results, "S3")
	if len(filtered) != 0 {
		t.Errorf("expected 0 S3 results, got %d", len(filtered))
	}
}

func TestFilterHighUsage(t *testing.T) {
	results := []QuotaResult{
		{Service: "EC2", QuotaName: "Instances", UsagePct: 95},
		{Service: "Lambda", QuotaName: "Concurrent", UsagePct: 50},
		{Service: "EC2", QuotaName: "EIPs", UsagePct: -1}, // Unknown usage
		{Service: "RDS", QuotaName: "DB instances", UsagePct: 80},
	}

	filtered := FilterHighUsage(results, 75)
	if len(filtered) != 2 {
		t.Errorf("expected 2 results above 75%%, got %d", len(filtered))
	}

	filtered = FilterHighUsage(results, 90)
	if len(filtered) != 1 {
		t.Errorf("expected 1 result above 90%%, got %d", len(filtered))
	}

	filtered = FilterHighUsage(results, 0)
	if len(filtered) != 3 {
		t.Errorf("expected 3 results above 0%% (excludes -1), got %d", len(filtered))
	}
}

func TestQuotaResult(t *testing.T) {
	r := QuotaResult{
		Service:    "EC2",
		QuotaName:  "Running On-Demand Standard instances",
		QuotaCode:  "L-1216C47A",
		Value:      256,
		Usage:      128,
		UsagePct:   50,
		Region:     "us-east-1",
		Adjustable: true,
	}

	if r.Service != "EC2" {
		t.Errorf("expected EC2, got %s", r.Service)
	}
	if r.UsagePct != 50 {
		t.Errorf("expected 50%%, got %.1f%%", r.UsagePct)
	}
	if !r.Adjustable {
		t.Error("expected adjustable to be true")
	}
}
