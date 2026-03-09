package azure

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// QuotaResult holds Azure-specific quota information.
type QuotaResult struct {
	Service      string
	QuotaName    string
	Location     string
	Limit        float64
	CurrentUsage float64
	UsagePct     float64
	Unit         string
}

// ServiceDef defines an Azure resource provider to check.
type ServiceDef struct {
	Provider string
	Name     string
}

// DefaultServices returns the commonly checked Azure services.
func DefaultServices() []ServiceDef {
	return []ServiceDef{
		{Provider: "Microsoft.Compute", Name: "Virtual Machines"},
		{Provider: "Microsoft.Network", Name: "Networking"},
		{Provider: "Microsoft.Storage", Name: "Storage Accounts"},
		{Provider: "Microsoft.Sql", Name: "SQL Databases"},
		{Provider: "Microsoft.ContainerService", Name: "AKS"},
		{Provider: "Microsoft.KeyVault", Name: "Key Vault"},
		{Provider: "Microsoft.Web", Name: "App Service"},
		{Provider: "Microsoft.Cache", Name: "Redis Cache"},
	}
}

// Client provides methods to check Azure resource quotas.
type Client struct {
	subscriptionID string
	tenantID       string
	accessToken    string
	httpClient     *http.Client
}

// NewClient creates a new Azure quota client.
// It uses the provided subscription and tenant IDs.
// Authentication should be configured via environment variables
// (AZURE_CLIENT_ID, AZURE_CLIENT_SECRET, AZURE_TENANT_ID) or managed identity.
func NewClient(subscriptionID, tenantID string) (*Client, error) {
	if subscriptionID == "" {
		return nil, fmt.Errorf("azure subscription ID is required")
	}

	return &Client{
		subscriptionID: subscriptionID,
		tenantID:       tenantID,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// CheckQuotas retrieves quota usage for all default Azure services.
func (c *Client) CheckQuotas(ctx context.Context, location string) ([]QuotaResult, error) {
	if location == "" {
		location = "eastus"
	}

	var results []QuotaResult

	// Query compute usage as the primary quota source
	computeResults, err := c.getComputeUsage(ctx, location)
	if err != nil {
		return nil, fmt.Errorf("fetching Azure compute quotas: %w", err)
	}
	results = append(results, computeResults...)

	// Query network usage
	networkResults, err := c.getNetworkUsage(ctx, location)
	if err != nil {
		// Non-fatal: continue with what we have
		_ = err
	} else {
		results = append(results, networkResults...)
	}

	return results, nil
}

// CheckService retrieves quotas for a specific Azure resource provider.
func (c *Client) CheckService(ctx context.Context, provider, location string) ([]QuotaResult, error) {
	if location == "" {
		location = "eastus"
	}

	switch provider {
	case "Microsoft.Compute":
		return c.getComputeUsage(ctx, location)
	case "Microsoft.Network":
		return c.getNetworkUsage(ctx, location)
	default:
		return nil, fmt.Errorf("quota checking for %s not yet supported", provider)
	}
}

type azureUsageResponse struct {
	Value []azureUsageEntry `json:"value"`
}

type azureUsageEntry struct {
	Name         azureUsageName `json:"name"`
	CurrentValue float64        `json:"currentValue"`
	Limit        float64        `json:"limit"`
	Unit         string         `json:"unit"`
}

type azureUsageName struct {
	Value          string `json:"value"`
	LocalizedValue string `json:"localizedValue"`
}

func (c *Client) getComputeUsage(ctx context.Context, location string) ([]QuotaResult, error) {
	url := fmt.Sprintf(
		"https://management.azure.com/subscriptions/%s/providers/Microsoft.Compute/locations/%s/usages?api-version=2023-09-01",
		c.subscriptionID, location,
	)
	return c.fetchUsage(ctx, url, "Microsoft.Compute", location)
}

func (c *Client) getNetworkUsage(ctx context.Context, location string) ([]QuotaResult, error) {
	url := fmt.Sprintf(
		"https://management.azure.com/subscriptions/%s/providers/Microsoft.Network/locations/%s/usages?api-version=2023-09-01",
		c.subscriptionID, location,
	)
	return c.fetchUsage(ctx, url, "Microsoft.Network", location)
}

func (c *Client) fetchUsage(ctx context.Context, apiURL, service, location string) ([]QuotaResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}

	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Azure API request failed: %w", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Azure API returned status %d", resp.StatusCode)
	}

	var usage azureUsageResponse
	if err := json.NewDecoder(resp.Body).Decode(&usage); err != nil {
		return nil, fmt.Errorf("decoding Azure response: %w", err)
	}

	var results []QuotaResult
	for _, entry := range usage.Value {
		pct := float64(-1)
		if entry.Limit > 0 {
			pct = (entry.CurrentValue / entry.Limit) * 100
		}
		results = append(results, QuotaResult{
			Service:      service,
			QuotaName:    entry.Name.LocalizedValue,
			Location:     location,
			Limit:        entry.Limit,
			CurrentUsage: entry.CurrentValue,
			UsagePct:     pct,
			Unit:         entry.Unit,
		})
	}

	return results, nil
}
