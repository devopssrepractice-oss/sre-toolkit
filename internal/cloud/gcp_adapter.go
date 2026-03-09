package cloud

import (
	"context"

	"github.com/devopssrepractice/sre-toolkit/internal/cloud/gcp"
	"github.com/devopssrepractice/sre-toolkit/internal/config"
)

// gcpAdapter wraps the GCP client to implement Provider.
type gcpAdapter struct {
	client *gcp.Client
}

func newGCPProvider(cfg config.GCPConfig) (*gcpAdapter, error) {
	client, err := gcp.NewClient(cfg.Project, cfg.Region)
	if err != nil {
		return nil, err
	}
	return &gcpAdapter{client: client}, nil
}

func (g *gcpAdapter) Name() string { return "gcp" }

func (g *gcpAdapter) CheckQuotas(ctx context.Context) ([]QuotaResult, error) {
	results, err := g.client.CheckQuotas(ctx)
	if err != nil {
		return nil, err
	}
	return convertGCPResults(results), nil
}

func (g *gcpAdapter) CheckService(ctx context.Context, service string) ([]QuotaResult, error) {
	results, err := g.client.CheckService(ctx, service)
	if err != nil {
		return nil, err
	}
	return convertGCPResults(results), nil
}

func (g *gcpAdapter) ListServices() []string {
	services := gcp.DefaultServices()
	names := make([]string, len(services))
	for i, s := range services {
		names[i] = s.Service
	}
	return names
}

func convertGCPResults(gcpResults []gcp.QuotaResult) []QuotaResult {
	results := make([]QuotaResult, len(gcpResults))
	for i, r := range gcpResults {
		results[i] = QuotaResult{
			Provider:    "gcp",
			Service:     r.Service,
			QuotaName:   r.QuotaName,
			QuotaCode:   r.Metric,
			Value:       r.Limit,
			Usage:       r.CurrentUsage,
			UsagePct:    r.UsagePct,
			Region:      r.Region,
			UsageSource: "gcp-api",
		}
	}
	return results
}
