package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/autoscaling"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// UsageFetcher queries AWS service APIs directly when CloudWatch metrics are
// unavailable. It acts as a fallback to provide real quota usage numbers.
type UsageFetcher struct {
	cfg    aws.Config
	region string
}

// NewUsageFetcher creates a fetcher backed by direct AWS API calls.
func NewUsageFetcher(cfg aws.Config, region string) *UsageFetcher {
	return &UsageFetcher{cfg: cfg, region: region}
}

// directUsageFunc is a function that returns (usage, error).
type directUsageFunc func(ctx context.Context) (float64, error)

// quotaFuncKey identifies a specific service+quota pair.
type quotaFuncKey struct {
	ServiceCode string
	QuotaCode   string
}

// GetUsage returns the current usage for a known service/quota combination.
// Returns -1 if the quota is not supported for direct API lookup.
func (f *UsageFetcher) GetUsage(ctx context.Context, serviceCode, quotaCode string) (float64, error) {
	fn, ok := f.lookupFunc()[quotaFuncKey{serviceCode, quotaCode}]
	if !ok {
		return -1, fmt.Errorf("no direct API lookup for %s/%s", serviceCode, quotaCode)
	}
	return fn(ctx)
}

// lookupFunc returns the mapping of quota keys to direct API query functions.
func (f *UsageFetcher) lookupFunc() map[quotaFuncKey]directUsageFunc {
	return map[quotaFuncKey]directUsageFunc{
		// EC2
		{"ec2", "L-0263D0A3"}: f.ec2ElasticIPs, // Elastic IPs

		// VPC
		{"vpc", "L-F678F1CE"}: f.ec2VPCs,            // VPCs per Region
		{"vpc", "L-E79EC296"}: f.ec2SecurityGroups,   // Security groups per VPC

		// Lambda
		{"lambda", "L-2ACBD22F"}: f.lambdaCodeStorage, // Function and layer storage

		// RDS
		{"rds", "L-7B6409FD"}: f.rdsDBInstances, // DB instances
		{"rds", "L-952B80B8"}: f.rdsDBClusters,  // DB clusters

		// S3
		{"s3", "L-DC2B2D3D"}: f.s3Buckets, // Buckets

		// IAM (global)
		{"iam", "L-F55AF5E4"}: f.iamUsers,  // Users
		{"iam", "L-FE177D64"}: f.iamRoles,  // Roles

		// ELB
		{"elasticloadbalancing", "L-53DA6B97"}: f.elbALBs, // Application Load Balancers
		{"elasticloadbalancing", "L-B6DF7632"}: f.elbNLBs, // Network Load Balancers

		// Auto Scaling
		{"autoscaling", "L-CDE20ADC"}: f.asgGroups, // Auto Scaling groups
	}
}

// --- EC2 ---

func (f *UsageFetcher) ec2ElasticIPs(ctx context.Context) (float64, error) {
	client := ec2.NewFromConfig(f.cfg)
	out, err := client.DescribeAddresses(ctx, &ec2.DescribeAddressesInput{})
	if err != nil {
		return -1, err
	}
	return float64(len(out.Addresses)), nil
}

func (f *UsageFetcher) ec2VPCs(ctx context.Context) (float64, error) {
	client := ec2.NewFromConfig(f.cfg)
	out, err := client.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{})
	if err != nil {
		return -1, err
	}
	return float64(len(out.Vpcs)), nil
}

func (f *UsageFetcher) ec2SecurityGroups(ctx context.Context) (float64, error) {
	client := ec2.NewFromConfig(f.cfg)
	// Count all security groups across VPCs in the region
	var count int
	paginator := ec2.NewDescribeSecurityGroupsPaginator(client, &ec2.DescribeSecurityGroupsInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return -1, err
		}
		count += len(page.SecurityGroups)
	}
	return float64(count), nil
}

// --- Lambda ---

func (f *UsageFetcher) lambdaCodeStorage(ctx context.Context) (float64, error) {
	client := lambda.NewFromConfig(f.cfg)
	out, err := client.GetAccountSettings(ctx, &lambda.GetAccountSettingsInput{})
	if err != nil {
		return -1, err
	}
	// TotalCodeSize is in bytes. The quota is measured in bytes (or MB depending on response).
	if out.AccountUsage != nil {
		return float64(out.AccountUsage.TotalCodeSize), nil
	}
	return -1, fmt.Errorf("no account usage data")
}

// --- RDS ---

func (f *UsageFetcher) rdsDBInstances(ctx context.Context) (float64, error) {
	client := rds.NewFromConfig(f.cfg)
	var count int
	paginator := rds.NewDescribeDBInstancesPaginator(client, &rds.DescribeDBInstancesInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return -1, err
		}
		count += len(page.DBInstances)
	}
	return float64(count), nil
}

func (f *UsageFetcher) rdsDBClusters(ctx context.Context) (float64, error) {
	client := rds.NewFromConfig(f.cfg)
	var count int
	paginator := rds.NewDescribeDBClustersPaginator(client, &rds.DescribeDBClustersInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return -1, err
		}
		count += len(page.DBClusters)
	}
	return float64(count), nil
}

// --- S3 ---

func (f *UsageFetcher) s3Buckets(ctx context.Context) (float64, error) {
	client := s3.NewFromConfig(f.cfg)
	out, err := client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return -1, err
	}
	return float64(len(out.Buckets)), nil
}

// --- IAM ---

func (f *UsageFetcher) iamUsers(ctx context.Context) (float64, error) {
	client := iam.NewFromConfig(f.cfg)
	out, err := client.GetAccountSummary(ctx, &iam.GetAccountSummaryInput{})
	if err != nil {
		return -1, err
	}
	if v, ok := out.SummaryMap["Users"]; ok {
		return float64(v), nil
	}
	return -1, fmt.Errorf("users count not in account summary")
}

func (f *UsageFetcher) iamRoles(ctx context.Context) (float64, error) {
	client := iam.NewFromConfig(f.cfg)
	out, err := client.GetAccountSummary(ctx, &iam.GetAccountSummaryInput{})
	if err != nil {
		return -1, err
	}
	if v, ok := out.SummaryMap["Roles"]; ok {
		return float64(v), nil
	}
	return -1, fmt.Errorf("roles count not in account summary")
}

// --- ELB ---

func (f *UsageFetcher) elbALBs(ctx context.Context) (float64, error) {
	client := elasticloadbalancingv2.NewFromConfig(f.cfg)
	var count int
	paginator := elasticloadbalancingv2.NewDescribeLoadBalancersPaginator(client, &elasticloadbalancingv2.DescribeLoadBalancersInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return -1, err
		}
		for _, lb := range page.LoadBalancers {
			if lb.Type == "application" {
				count++
			}
		}
	}
	return float64(count), nil
}

func (f *UsageFetcher) elbNLBs(ctx context.Context) (float64, error) {
	client := elasticloadbalancingv2.NewFromConfig(f.cfg)
	var count int
	paginator := elasticloadbalancingv2.NewDescribeLoadBalancersPaginator(client, &elasticloadbalancingv2.DescribeLoadBalancersInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return -1, err
		}
		for _, lb := range page.LoadBalancers {
			if lb.Type == "network" {
				count++
			}
		}
	}
	return float64(count), nil
}

// --- Auto Scaling ---

func (f *UsageFetcher) asgGroups(ctx context.Context) (float64, error) {
	client := autoscaling.NewFromConfig(f.cfg)
	var count int
	paginator := autoscaling.NewDescribeAutoScalingGroupsPaginator(client, &autoscaling.DescribeAutoScalingGroupsInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return -1, err
		}
		count += len(page.AutoScalingGroups)
	}
	return float64(count), nil
}
