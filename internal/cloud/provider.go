package cloud

import "context"

// QuotaResult holds the usage and limit for a single cloud resource quota.
// This is the provider-agnostic version used across AWS, Azure, GCP, and Kubernetes.
type QuotaResult struct {
	Provider     string  `json:"provider"`      // aws, azure, gcp, kubernetes
	Service      string  `json:"service"`
	QuotaName    string  `json:"quota_name"`
	QuotaCode    string  `json:"quota_code"`
	Value        float64 `json:"value"`          // Allocated limit
	DefaultValue float64 `json:"default_value"`  // Default limit before adjustments
	Usage        float64 `json:"usage"`          // Current usage (-1 if unavailable)
	UsagePct     float64 `json:"usage_pct"`      // Usage percentage (-1 if unavailable)
	Region       string  `json:"region"`
	Adjustable   bool    `json:"adjustable"`
	UsageSource  string  `json:"usage_source"`
}

// Provider defines the interface for cloud quota checking across providers.
type Provider interface {
	// Name returns the provider identifier (e.g., "aws", "azure", "gcp", "kubernetes").
	Name() string

	// CheckQuotas retrieves quotas for all default services.
	CheckQuotas(ctx context.Context) ([]QuotaResult, error)

	// CheckService retrieves quotas for a specific service.
	CheckService(ctx context.Context, service string) ([]QuotaResult, error)

	// ListServices returns the available services for this provider.
	ListServices() []string
}
