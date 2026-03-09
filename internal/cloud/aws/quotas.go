package aws

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-sdk-go-v2/service/servicequotas"
	sqtypes "github.com/aws/aws-sdk-go-v2/service/servicequotas/types"
)

// QuotaResult holds the usage and limit for a single AWS service quota.
type QuotaResult struct {
	Service      string
	QuotaName    string
	QuotaCode    string
	Value        float64 // Allocated limit value
	DefaultValue float64 // Default limit (before any adjustments)
	Usage        float64 // Current usage (if available, otherwise -1)
	UsagePct     float64 // Usage percentage (if usage is available, otherwise -1)
	Region       string
	Adjustable   bool
	UsageSource  string // "cloudwatch", "api", or "" (unknown)
}

// ServiceDef describes an AWS service and its important quotas.
type ServiceDef struct {
	ServiceCode string
	ServiceName string
	QuotaCodes  []string // Specific quota codes to check; empty = list all
}

// DefaultServices returns the top AWS services with their most important quotas.
func DefaultServices() []ServiceDef {
	return []ServiceDef{
		{
			ServiceCode: "ec2",
			ServiceName: "EC2",
			QuotaCodes: []string{
				"L-1216C47A", // Running On-Demand Standard instances
				"L-34B43A08", // All Standard Spot Instance Requests
				"L-0263D0A3", // Number of EIPs
			},
		},
		{
			ServiceCode: "vpc",
			ServiceName: "VPC",
			QuotaCodes: []string{
				"L-F678F1CE", // VPCs per Region
				"L-A4707A72", // Internet gateways per Region
				"L-FE5A380F", // Subnets per VPC
				"L-E79EC296", // Security groups per VPC
			},
		},
		{
			ServiceCode: "elasticloadbalancing",
			ServiceName: "ELB",
			QuotaCodes: []string{
				"L-53DA6B97", // Application Load Balancers per Region
				"L-B6DF7632", // Network Load Balancers per Region
				"L-7E6692B2", // Listeners per Application Load Balancer
				"L-7EED9B64", // Target groups per Region
			},
		},
		{
			ServiceCode: "ebs",
			ServiceName: "EBS",
			QuotaCodes: []string{
				"L-D18FCD1D", // General Purpose SSD (gp2) volume storage
				"L-7A658000", // General Purpose SSD (gp3) volume storage
				"L-309BACF6", // Provisioned IOPS SSD (io1) volume storage
				"L-B3A130E0", // Number of EBS snapshots
			},
		},
		{
			ServiceCode: "lambda",
			ServiceName: "Lambda",
			QuotaCodes: []string{
				"L-B99A9384", // Concurrent executions
				"L-2ACBD22F", // Function and layer storage
			},
		},
		{
			ServiceCode: "rds",
			ServiceName: "RDS",
			QuotaCodes: []string{
				"L-7B6409FD", // DB instances
				"L-952B80B8", // DB clusters
				"L-DE55804A", // Total storage for all DB instances
				"L-9B510759", // Manual DB instance snapshots
			},
		},
		{
			ServiceCode: "s3",
			ServiceName: "S3",
			QuotaCodes: []string{
				"L-DC2B2D3D", // Buckets
			},
		},
		{
			ServiceCode: "iam",
			ServiceName: "IAM",
			QuotaCodes: []string{
				"L-F55AF5E4", // Users
				"L-FE177D64", // Roles
				"L-DB2E81A0", // Policies per account
				"L-F4A5425F", // Instance profiles
			},
		},
		{
			ServiceCode: "autoscaling",
			ServiceName: "Auto Scaling",
			QuotaCodes: []string{
				"L-CDE20ADC", // Auto Scaling groups per region
				"L-6B80B8FA", // Launch configurations per region
			},
		},
		{
			ServiceCode: "monitoring",
			ServiceName: "CloudWatch",
			QuotaCodes: []string{
				"L-A07A5B20", // Number of CloudWatch alarms
				"L-E3172B36", // Number of custom metrics
			},
		},
	}
}

// Client provides methods to check AWS service quotas.
type Client struct {
	sqClient     *servicequotas.Client
	cwClient     *cloudwatch.Client
	usageFetcher *UsageFetcher
	region       string
	cfg          aws.Config
}

// NewClient creates a new AWS quota checker client.
func NewClient(ctx context.Context, region, profile string) (*Client, error) {
	var opts []func(*awsconfig.LoadOptions) error

	if region != "" {
		opts = append(opts, awsconfig.WithRegion(region))
	}
	if profile != "" {
		opts = append(opts, awsconfig.WithSharedConfigProfile(profile))
	}

	cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("loading AWS config: %w", err)
	}

	resolvedRegion := cfg.Region
	if resolvedRegion == "" {
		resolvedRegion = "us-east-1"
	}

	return &Client{
		sqClient:     servicequotas.NewFromConfig(cfg),
		cwClient:     cloudwatch.NewFromConfig(cfg),
		usageFetcher: NewUsageFetcher(cfg, resolvedRegion),
		region:       resolvedRegion,
		cfg:          cfg,
	}, nil
}

// CheckQuotas retrieves quota values for the given services.
// If services is nil, DefaultServices() is used.
func (c *Client) CheckQuotas(ctx context.Context, services []ServiceDef) ([]QuotaResult, error) {
	if services == nil {
		services = DefaultServices()
	}

	var results []QuotaResult

	for _, svc := range services {
		for _, code := range svc.QuotaCodes {
			result, err := c.getQuota(ctx, svc, code)
			if err != nil {
				// Skip quotas that error (e.g., not available in region)
				continue
			}
			results = append(results, *result)
		}
	}

	return results, nil
}

// CheckService retrieves quotas for a single service by code.
func (c *Client) CheckService(ctx context.Context, serviceCode string) ([]QuotaResult, error) {
	var results []QuotaResult

	paginator := servicequotas.NewListServiceQuotasPaginator(c.sqClient, &servicequotas.ListServiceQuotasInput{
		ServiceCode: aws.String(serviceCode),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing quotas for %s: %w", serviceCode, err)
		}

		for _, q := range page.Quotas {
			result := QuotaResult{
				Service:    serviceCode,
				QuotaName:  aws.ToString(q.QuotaName),
				QuotaCode:  aws.ToString(q.QuotaCode),
				Value:      aws.ToFloat64(q.Value),
				Usage:      -1,
				UsagePct:   -1,
				Region:     c.region,
				Adjustable: q.Adjustable,
			}

			if q.UsageMetric != nil {
				usage, source, err := c.getUsageFromMetric(ctx, q.UsageMetric)
				if err == nil && usage >= 0 {
					result.Usage = usage
					result.UsageSource = source
					if result.Value > 0 {
						result.UsagePct = (usage / result.Value) * 100
					}
				}
			}

			results = append(results, result)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].QuotaName < results[j].QuotaName
	})

	return results, nil
}

// getQuota retrieves a single quota value.
func (c *Client) getQuota(ctx context.Context, svc ServiceDef, quotaCode string) (*QuotaResult, error) {
	out, err := c.sqClient.GetServiceQuota(ctx, &servicequotas.GetServiceQuotaInput{
		ServiceCode: aws.String(svc.ServiceCode),
		QuotaCode:   aws.String(quotaCode),
	})
	if err != nil {
		return nil, err
	}

	q := out.Quota
	result := &QuotaResult{
		Service:    svc.ServiceName,
		QuotaName:  aws.ToString(q.QuotaName),
		QuotaCode:  aws.ToString(q.QuotaCode),
		Value:      aws.ToFloat64(q.Value),
		Usage:      -1,
		UsagePct:   -1,
		Region:     c.region,
		Adjustable: q.Adjustable,
	}

	// Try to get usage via CloudWatch metric
	if q.UsageMetric != nil {
		usage, source, err := c.getUsageFromMetric(ctx, q.UsageMetric)
		if err == nil && usage >= 0 {
			result.Usage = usage
			result.UsageSource = source
			if result.Value > 0 {
				result.UsagePct = (usage / result.Value) * 100
			}
		}
	}

	// Fallback to direct service API if CloudWatch didn't return usage
	if result.Usage < 0 {
		usage, err := c.usageFetcher.GetUsage(ctx, svc.ServiceCode, quotaCode)
		if err == nil && usage >= 0 {
			result.Usage = usage
			result.UsageSource = "api"
			if result.Value > 0 {
				result.UsagePct = (usage / result.Value) * 100
			}
		}
	}

	return result, nil
}

// getUsageFromMetric retrieves the current usage by querying CloudWatch
// using the metric info from the Service Quotas API response.
func (c *Client) getUsageFromMetric(ctx context.Context, metric *sqtypes.MetricInfo) (float64, string, error) {
	if metric == nil {
		return -1, "", fmt.Errorf("no usage metric available")
	}

	ns := aws.ToString(metric.MetricNamespace)
	name := aws.ToString(metric.MetricName)
	if ns == "" || name == "" {
		return -1, "", fmt.Errorf("incomplete metric info")
	}

	// Build dimensions from the usage metric definition
	var dims []cwtypes.Dimension
	for k, v := range metric.MetricDimensions {
		dims = append(dims, cwtypes.Dimension{
			Name:  aws.String(k),
			Value: aws.String(v),
		})
	}

	// Determine the statistic to use (default to Maximum)
	stat := "Maximum"
	if metric.MetricStatisticRecommendation != nil {
		stat = aws.ToString(metric.MetricStatisticRecommendation)
	}

	now := time.Now()
	out, err := c.cwClient.GetMetricStatistics(ctx, &cloudwatch.GetMetricStatisticsInput{
		Namespace:  aws.String(ns),
		MetricName: aws.String(name),
		Dimensions: dims,
		StartTime:  aws.Time(now.Add(-1 * time.Hour)),
		EndTime:    aws.Time(now),
		Period:     aws.Int32(3600),
		Statistics: toStatistics(stat),
	})
	if err != nil {
		return -1, "", fmt.Errorf("cloudwatch query: %w", err)
	}

	if len(out.Datapoints) == 0 {
		return -1, "", fmt.Errorf("no datapoints")
	}

	// Get the most recent datapoint
	latest := out.Datapoints[0]
	for _, dp := range out.Datapoints[1:] {
		if dp.Timestamp != nil && latest.Timestamp != nil && dp.Timestamp.After(*latest.Timestamp) {
			latest = dp
		}
	}

	val := extractStatValue(latest, stat)
	return val, "cloudwatch", nil
}

// toStatistics converts a string stat name to the CloudWatch Statistics slice.
func toStatistics(stat string) []cwtypes.Statistic {
	switch stat {
	case "Average":
		return []cwtypes.Statistic{cwtypes.StatisticAverage}
	case "Sum":
		return []cwtypes.Statistic{cwtypes.StatisticSum}
	case "Minimum":
		return []cwtypes.Statistic{cwtypes.StatisticMinimum}
	case "SampleCount":
		return []cwtypes.Statistic{cwtypes.StatisticSampleCount}
	default:
		return []cwtypes.Statistic{cwtypes.StatisticMaximum}
	}
}

// extractStatValue pulls the right value from a CloudWatch datapoint.
func extractStatValue(dp cwtypes.Datapoint, stat string) float64 {
	switch stat {
	case "Average":
		if dp.Average != nil {
			return *dp.Average
		}
	case "Sum":
		if dp.Sum != nil {
			return *dp.Sum
		}
	case "Minimum":
		if dp.Minimum != nil {
			return *dp.Minimum
		}
	case "SampleCount":
		if dp.SampleCount != nil {
			return *dp.SampleCount
		}
	default:
		if dp.Maximum != nil {
			return *dp.Maximum
		}
	}
	return -1
}

// FilterByService filters results to only include a specific service.
func FilterByService(results []QuotaResult, service string) []QuotaResult {
	var filtered []QuotaResult
	for _, r := range results {
		if r.Service == service {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

// FilterHighUsage filters results to only include quotas above a threshold percentage.
func FilterHighUsage(results []QuotaResult, threshold float64) []QuotaResult {
	var filtered []QuotaResult
	for _, r := range results {
		if r.UsagePct >= threshold {
			filtered = append(filtered, r)
		}
	}
	return filtered
}
