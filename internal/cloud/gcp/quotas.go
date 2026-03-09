package gcp

import (
	"context"
	"fmt"

	compute "google.golang.org/api/compute/v1"
	"google.golang.org/api/option"
)

// QuotaResult holds GCP-specific quota information.
type QuotaResult struct {
	Service      string
	QuotaName    string
	Region       string
	Limit        float64
	CurrentUsage float64
	UsagePct     float64
	Metric       string
}

// ServiceDef defines a GCP service to check quotas for.
type ServiceDef struct {
	Service string
	Name    string
}

// DefaultServices returns the commonly checked GCP services.
func DefaultServices() []ServiceDef {
	return []ServiceDef{
		{Service: "compute.googleapis.com", Name: "Compute Engine"},
		{Service: "container.googleapis.com", Name: "GKE"},
		{Service: "sqladmin.googleapis.com", Name: "Cloud SQL"},
		{Service: "storage.googleapis.com", Name: "Cloud Storage"},
		{Service: "iam.googleapis.com", Name: "IAM"},
		{Service: "cloudfunctions.googleapis.com", Name: "Cloud Functions"},
		{Service: "run.googleapis.com", Name: "Cloud Run"},
		{Service: "pubsub.googleapis.com", Name: "Pub/Sub"},
	}
}

// Client provides methods to check GCP resource quotas.
type Client struct {
	project string
	region  string
	service *compute.Service
}

// NewClient creates a new GCP quota client.
// Authentication uses Application Default Credentials (ADC) which supports
// GOOGLE_APPLICATION_CREDENTIALS, gcloud auth, and GCE metadata service.
func NewClient(project, region string, opts ...option.ClientOption) (*Client, error) {
	if project == "" {
		return nil, fmt.Errorf("GCP project ID is required")
	}
	if region == "" {
		region = "us-central1"
	}

	svc, err := compute.NewService(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("gcp compute service: %w", err)
	}

	return &Client{
		project: project,
		region:  region,
		service: svc,
	}, nil
}

// CheckQuotas retrieves compute region quotas for the project.
func (c *Client) CheckQuotas(ctx context.Context) ([]QuotaResult, error) {
	return c.getComputeQuotas(ctx, c.region)
}

// CheckService retrieves quotas for a specific GCP service.
func (c *Client) CheckService(ctx context.Context, service string) ([]QuotaResult, error) {
	switch service {
	case "compute.googleapis.com":
		return c.getComputeQuotas(ctx, c.region)
	default:
		return nil, fmt.Errorf("quota checking for %s not yet supported", service)
	}
}

func (c *Client) getComputeQuotas(ctx context.Context, region string) ([]QuotaResult, error) {
	regionInfo, err := c.service.Regions.Get(c.project, region).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("GCP regions.get failed: %w", err)
	}

	var results []QuotaResult
	for _, q := range regionInfo.Quotas {
		pct := float64(-1)
		if q.Limit > 0 {
			pct = (q.Usage / q.Limit) * 100
		}
		results = append(results, QuotaResult{
			Service:      "compute.googleapis.com",
			QuotaName:    q.Metric,
			Region:       region,
			Limit:        q.Limit,
			CurrentUsage: q.Usage,
			UsagePct:     pct,
			Metric:       q.Metric,
		})
	}

	return results, nil
}
