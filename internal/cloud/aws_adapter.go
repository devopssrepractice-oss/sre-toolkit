package cloud

import (
	"context"

	"github.com/devopssrepractice/sre-toolkit/internal/cloud/aws"
	"github.com/devopssrepractice/sre-toolkit/internal/config"
)

// awsAdapter wraps the existing aws.Client to implement Provider.
type awsAdapter struct {
	client *aws.Client
}

func newAWSAdapter(ctx context.Context, cfg config.AWSConfig) (*awsAdapter, error) {
	client, err := aws.NewClient(ctx, cfg.Region, cfg.Profile)
	if err != nil {
		return nil, err
	}
	return &awsAdapter{client: client}, nil
}

func (a *awsAdapter) Name() string { return "aws" }

func (a *awsAdapter) CheckQuotas(ctx context.Context) ([]QuotaResult, error) {
	results, err := a.client.CheckQuotas(ctx, nil)
	if err != nil {
		return nil, err
	}
	return convertAWSResults(results), nil
}

func (a *awsAdapter) CheckService(ctx context.Context, service string) ([]QuotaResult, error) {
	results, err := a.client.CheckService(ctx, service)
	if err != nil {
		return nil, err
	}
	return convertAWSResults(results), nil
}

func (a *awsAdapter) ListServices() []string {
	services := aws.DefaultServices()
	names := make([]string, len(services))
	for i, s := range services {
		names[i] = s.ServiceCode
	}
	return names
}

func convertAWSResults(awsResults []aws.QuotaResult) []QuotaResult {
	results := make([]QuotaResult, len(awsResults))
	for i, r := range awsResults {
		results[i] = QuotaResult{
			Provider:     "aws",
			Service:      r.Service,
			QuotaName:    r.QuotaName,
			QuotaCode:    r.QuotaCode,
			Value:        r.Value,
			DefaultValue: r.DefaultValue,
			Usage:        r.Usage,
			UsagePct:     r.UsagePct,
			Region:       r.Region,
			Adjustable:   r.Adjustable,
			UsageSource:  r.UsageSource,
		}
	}
	return results
}
