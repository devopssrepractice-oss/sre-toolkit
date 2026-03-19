package cloud

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/devopssrepractice-oss/sre-toolkit/internal/cli"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/cloud"
	awscloud "github.com/devopssrepractice-oss/sre-toolkit/internal/cloud/aws"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/config"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/integrations/slack"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/tui"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	quotasProvider   string
	quotasRegion     string
	quotasProfile    string
	quotasService    string
	quotasWarn       float64
	quotasAll        bool
	quotasAllRegions bool
	quotasNotify     bool
)

var quotasCmd = &cobra.Command{
	Use:   "quotas",
	Short: "Check cloud service quota usage and limits",
	Long: `Query cloud provider APIs to show current resource limits and usage.

Supports AWS (default), Azure, GCP, and Kubernetes. Use --provider to select.

For AWS: checks the top 10 services (EC2, VPC, ELB, EBS, Lambda, RDS, S3, IAM,
Auto Scaling, CloudWatch). Use --service to filter, or --warn for threshold alerts.

For Azure/GCP: uses official SDKs with default credential chains.
For Kubernetes: uses kubectl to query ResourceQuotas.`,
	Example: `  # Check AWS quotas (default)
  sre-toolkit cloud quotas

  # Check Azure quotas
  sre-toolkit cloud quotas --provider azure

  # Check GCP quotas
  sre-toolkit cloud quotas --provider gcp

  # Check Kubernetes resource quotas
  sre-toolkit cloud quotas --provider kubernetes

  # Check quotas in a specific region
  sre-toolkit cloud quotas --region us-west-2

  # Show only quotas above 75% usage
  sre-toolkit cloud quotas --warn 75`,
	RunE: runQuotas,
}

func init() {
	quotasCmd.Flags().StringVar(&quotasProvider, "provider", "aws", "cloud provider: aws, azure, gcp, kubernetes")
	quotasCmd.Flags().StringVar(&quotasRegion, "region", "", "AWS region (default: from AWS config)")
	quotasCmd.Flags().StringVar(&quotasProfile, "profile", "", "AWS named profile")
	quotasCmd.Flags().StringVar(&quotasService, "service", "", "filter by service code (e.g., ec2, lambda, rds)")
	quotasCmd.Flags().Float64Var(&quotasWarn, "warn", 0, "only show quotas with usage >= this percentage")
	quotasCmd.Flags().BoolVar(&quotasAll, "all", false, "list all quotas per service (not just curated)")
	quotasCmd.Flags().BoolVar(&quotasAllRegions, "all-regions", false, "check quotas across all common AWS regions")
	quotasCmd.Flags().BoolVar(&quotasNotify, "notify", false, "send Slack notification for quotas above warning threshold")
}

func runQuotas(cmd *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermCloudRead); err != nil {
		return err
	}

	// Route non-AWS providers through the generic Provider interface
	if quotasProvider != "" && quotasProvider != "aws" {
		return runGenericQuotas(cmd, quotasProvider)
	}

	ctx := context.Background()

	// Override from config if flags not set
	if quotasRegion == "" {
		quotasRegion = viper.GetString("cloud.aws.region")
	}
	if quotasProfile == "" {
		quotasProfile = viper.GetString("cloud.aws.profile")
	}

	fmt.Println(tui.SectionHeader("☁️", "AWS Service Quotas"))

	var results []awscloud.QuotaResult

	if quotasAllRegions {
		regions := commonAWSRegions()
		for _, region := range regions {
			regionClient, err := awscloud.NewClient(ctx, region, quotasProfile)
			if err != nil {
				if cli.IsVerbose() {
					tui.Logger.Debug("Skipping region", "region", region, "err", err)
				}
				continue
			}
			regionResults, err := queryQuotas(ctx, regionClient)
			if err != nil {
				if cli.IsVerbose() {
					tui.Logger.Warn("Error in region", "region", region, "err", err)
				}
				continue
			}
			// Tag results with region
			for i := range regionResults {
				regionResults[i].Region = region
			}
			results = append(results, regionResults...)
		}
	} else {
		client, err := awscloud.NewClient(ctx, quotasRegion, quotasProfile)
		if err != nil {
			return fmt.Errorf("initializing AWS client: %w", err)
		}
		results, err = queryQuotas(ctx, client)
		if err != nil {
			return err
		}
	}

	if quotasWarn > 0 {
		results = awscloud.FilterHighUsage(results, quotasWarn)
	}

	if len(results) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No quotas found matching criteria."))
		return nil
	}

	formatter := output.NewFormatter(cli.GetOutputFormat())

	headers := []string{"SERVICE", "QUOTA", "ALLOCATED", "USED", "USAGE %", "ADJUSTABLE", "SOURCE"}
	if quotasAllRegions {
		headers = append([]string{"REGION"}, headers...)
	}

	td := &output.TableData{
		Headers: headers,
	}

	for _, r := range results {
		row := []string{
			r.Service,
			r.QuotaName,
			awscloud.FormatValue(r.Value),
			awscloud.FormatUsageValue(r.Usage),
			awscloud.FormatUsage(r.UsagePct),
			awscloud.FormatAdjustable(r.Adjustable),
			awscloud.FormatSource(r.UsageSource),
		}
		if quotasAllRegions {
			row = append([]string{r.Region}, row...)
		}
		td.Rows = append(td.Rows, row)
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}

	// Send Slack notification for quota breaches
	if quotasNotify && quotasWarn > 0 && len(results) > 0 {
		notifyQuotaBreaches(results)
	}

	fmt.Print(tui.BrandingFooter())
	return nil
}

func queryQuotas(ctx context.Context, client *awscloud.Client) ([]awscloud.QuotaResult, error) {
	if quotasService != "" {
		results, err := client.CheckService(ctx, quotasService)
		if err != nil {
			return nil, fmt.Errorf("checking service %s: %w", quotasService, err)
		}
		return results, nil
	}
	if quotasAll {
		var results []awscloud.QuotaResult
		for _, svc := range awscloud.DefaultServices() {
			svcResults, svcErr := client.CheckService(ctx, svc.ServiceCode)
			if svcErr != nil {
				continue
			}
			results = append(results, svcResults...)
		}
		return results, nil
	}
	results, err := client.CheckQuotas(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("checking quotas: %w", err)
	}
	return results, nil
}

func commonAWSRegions() []string {
	return []string{
		"us-east-1", "us-east-2", "us-west-1", "us-west-2",
		"eu-west-1", "eu-west-2", "eu-central-1",
		"ap-southeast-1", "ap-southeast-2", "ap-northeast-1",
	}
}

// runGenericQuotas handles Azure, GCP, and Kubernetes providers via the Provider interface.
func runGenericQuotas(cmd *cobra.Command, provider string) error {
	ctx := context.Background()

	cfg := config.CloudConfig{
		Azure: config.AzureConfig{
			SubscriptionID: viper.GetString("cloud.azure.subscription_id"),
			TenantID:       viper.GetString("cloud.azure.tenant_id"),
		},
		GCP: config.GCPConfig{
			Project: viper.GetString("cloud.gcp.project"),
			Region:  viper.GetString("cloud.gcp.region"),
		},
		Kubernetes: config.KubernetesConfig{
			Kubeconfig: viper.GetString("cloud.kubernetes.kubeconfig"),
			Context:    viper.GetString("cloud.kubernetes.context"),
		},
	}

	p, err := cloud.NewProvider(ctx, provider, cfg)
	if err != nil {
		return fmt.Errorf("initializing %s provider: %w", provider, err)
	}

	providerLabel := strings.ToUpper(provider)
	fmt.Println(tui.SectionHeader("☁️", providerLabel+" Resource Quotas"))

	var results []cloud.QuotaResult
	if quotasService != "" {
		results, err = p.CheckService(ctx, quotasService)
	} else {
		results, err = p.CheckQuotas(ctx)
	}
	if err != nil {
		return fmt.Errorf("%s quota check: %w", provider, err)
	}

	// Filter by warning threshold
	if quotasWarn > 0 {
		var filtered []cloud.QuotaResult
		for _, r := range results {
			if r.UsagePct >= quotasWarn {
				filtered = append(filtered, r)
			}
		}
		results = filtered
	}

	if len(results) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No quotas found matching criteria."))
		return nil
	}

	formatter := output.NewFormatter(cli.GetOutputFormat())
	td := &output.TableData{
		Headers: []string{"SERVICE", "QUOTA", "LIMIT", "USED", "USAGE %", "REGION"},
	}
	for _, r := range results {
		usageFmt := "N/A"
		if r.UsagePct >= 0 {
			usageFmt = fmt.Sprintf("%.1f%%", r.UsagePct)
		}
		td.Rows = append(td.Rows, []string{
			r.Service,
			r.QuotaName,
			fmt.Sprintf("%.0f", r.Value),
			fmt.Sprintf("%.0f", r.Usage),
			usageFmt,
			r.Region,
		})
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}

	fmt.Print(tui.BrandingFooter())
	return nil
}

func notifyQuotaBreaches(results []awscloud.QuotaResult) {
	webhook := viper.GetString("integrations.slack.webhook_url")
	if webhook == "" {
		if cli.IsVerbose() {
			tui.Logger.Debug("Slack not configured for quota notifications")
		}
		return
	}

	notifier, err := slack.NewNotifier(webhook, viper.GetString("integrations.slack.channel"))
	if err != nil {
		if cli.IsVerbose() {
			tui.Logger.Error("Invalid Slack webhook", "err", err)
		}
		return
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("⚠️ *AWS Quota Warning* — %d quotas above %.0f%% usage:\n", len(results), quotasWarn))
	for _, r := range results {
		region := r.Region
		if region == "" {
			region = "default"
		}
		sb.WriteString(fmt.Sprintf("• %s / %s: %.1f%% used (%s)\n", r.Service, r.QuotaName, r.UsagePct, region))
	}

	if err := notifier.SendMessage(sb.String()); err != nil {
		tui.Logger.Error("Slack quota notification failed", "err", err)
	} else {
		fmt.Println(tui.StatusHealthy.Render("  Slack quota alert sent"))
	}
}
