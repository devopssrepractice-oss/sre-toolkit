package cloud

import (
	"context"

	"github.com/devopssrepractice/sre-toolkit/internal/cloud/azure"
	"github.com/devopssrepractice/sre-toolkit/internal/config"
)

// azureAdapter wraps the Azure client to implement Provider.
type azureAdapter struct {
	client *azure.Client
	cfg    config.AzureConfig
}

func newAzureProvider(cfg config.AzureConfig) (*azureAdapter, error) {
	client, err := azure.NewClient(cfg.SubscriptionID, cfg.TenantID)
	if err != nil {
		return nil, err
	}
	return &azureAdapter{client: client, cfg: cfg}, nil
}

func (a *azureAdapter) Name() string { return "azure" }

func (a *azureAdapter) CheckQuotas(ctx context.Context) ([]QuotaResult, error) {
	results, err := a.client.CheckQuotas(ctx, "")
	if err != nil {
		return nil, err
	}
	return convertAzureResults(results), nil
}

func (a *azureAdapter) CheckService(ctx context.Context, service string) ([]QuotaResult, error) {
	results, err := a.client.CheckService(ctx, service, "")
	if err != nil {
		return nil, err
	}
	return convertAzureResults(results), nil
}

func (a *azureAdapter) ListServices() []string {
	services := azure.DefaultServices()
	names := make([]string, len(services))
	for i, s := range services {
		names[i] = s.Provider
	}
	return names
}

func convertAzureResults(azureResults []azure.QuotaResult) []QuotaResult {
	results := make([]QuotaResult, len(azureResults))
	for i, r := range azureResults {
		results[i] = QuotaResult{
			Provider:    "azure",
			Service:     r.Service,
			QuotaName:   r.QuotaName,
			Value:       r.Limit,
			Usage:       r.CurrentUsage,
			UsagePct:    r.UsagePct,
			Region:      r.Location,
			UsageSource: "azure-api",
		}
	}
	return results
}
