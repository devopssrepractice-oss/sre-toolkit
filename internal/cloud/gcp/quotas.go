package gcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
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
	project    string
	region     string
	httpClient *http.Client
}

// NewClient creates a new GCP quota client.
// Authentication should be configured via ADC (GOOGLE_APPLICATION_CREDENTIALS)
// or gcloud auth application-default login.
func NewClient(project, region string) (*Client, error) {
	if project == "" {
		return nil, fmt.Errorf("GCP project ID is required")
	}
	if region == "" {
		region = "us-central1"
	}

	return &Client{
		project: project,
		region:  region,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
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

type gcpRegionResponse struct {
	Quotas []gcpQuota `json:"quotas"`
}

type gcpQuota struct {
	Metric string  `json:"metric"`
	Limit  float64 `json:"limit"`
	Usage  float64 `json:"usage"`
}

func (c *Client) getComputeQuotas(ctx context.Context, region string) ([]QuotaResult, error) {
	url := fmt.Sprintf(
		"https://compute.googleapis.com/compute/v1/projects/%s/regions/%s",
		c.project, region,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GCP API request failed: %w", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GCP API returned status %d", resp.StatusCode)
	}

	var regionResp gcpRegionResponse
	if err := json.NewDecoder(resp.Body).Decode(&regionResp); err != nil {
		return nil, fmt.Errorf("decoding GCP response: %w", err)
	}

	var results []QuotaResult
	for _, q := range regionResp.Quotas {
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
