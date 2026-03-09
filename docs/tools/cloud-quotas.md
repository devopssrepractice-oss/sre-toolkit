# AWS FinOps — Cloud Quota Checker

The Cloud module checks AWS service quotas (limits) and usage across your account to prevent hitting resource limits unexpectedly.

## Supported Services

| Service | Code | Tracked Quotas |
|---------|------|----------------|
| EC2 | `ec2` | On-Demand instances, Spot requests, EIPs |
| VPC | `vpc` | VPCs, Internet Gateways, Subnets, Security Groups |
| ELB | `elasticloadbalancing` | ALBs, NLBs, Listeners, Target Groups |
| EBS | `ebs` | gp2/gp3/io1 Storage, Snapshots |
| Lambda | `lambda` | Concurrent Executions, Storage |
| RDS | `rds` | DB Instances, Clusters, Storage, Snapshots |
| S3 | `s3` | Buckets |
| IAM | `iam` | Users, Roles, Policies, Instance Profiles |
| Auto Scaling | `autoscaling` | ASGs, Launch Configurations |
| CloudWatch | `monitoring` | Alarms, Custom Metrics |

## Commands

### `cloud quotas`

Check AWS service quota limits and usage.

```bash
# Check all default service quotas
sre-toolkit cloud quotas

# Check quotas in a specific region
sre-toolkit cloud quotas --region us-west-2

# Check only EC2 quotas
sre-toolkit cloud quotas --service ec2

# Show only quotas above 75% usage
sre-toolkit cloud quotas --warn 75

# List ALL quotas for every default service (not just curated)
sre-toolkit cloud quotas --all

# Use a named AWS profile
sre-toolkit cloud quotas --profile production

# Output as JSON
sre-toolkit cloud quotas -o json
```

**Flags:**

| Flag | Description |
|------|-------------|
| `--region` | AWS region (default: from AWS config/env) |
| `--profile` | AWS named profile |
| `--service` | Filter by service code (e.g., `ec2`, `lambda`) |
| `--warn` | Only show quotas with usage >= this percentage |
| `--all` | List all quotas per service, not just curated |

### `cloud services`

List all supported AWS services and how many quotas are tracked.

```bash
sre-toolkit cloud services
```

## AWS Authentication

The toolkit uses the standard AWS SDK credential chain:

1. **Environment variables**: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`
2. **Shared credentials file**: `~/.aws/credentials`
3. **AWS config file profile**: `~/.aws/config` (with `--profile` flag)
4. **EC2 Instance Metadata** (IAM role) — when running on EC2
5. **ECS Container Credentials** — when running in ECS

### Required IAM Permissions

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ServiceQuotas",
      "Effect": "Allow",
      "Action": [
        "servicequotas:GetServiceQuota",
        "servicequotas:ListServiceQuotas"
      ],
      "Resource": "*"
    },
    {
      "Sid": "CloudWatchUsageMetrics",
      "Effect": "Allow",
      "Action": [
        "cloudwatch:GetMetricStatistics"
      ],
      "Resource": "*"
    },
    {
      "Sid": "DirectAPIFallback",
      "Effect": "Allow",
      "Action": [
        "ec2:DescribeAddresses",
        "ec2:DescribeVpcs",
        "ec2:DescribeSecurityGroups",
        "lambda:GetAccountSettings",
        "rds:DescribeDBInstances",
        "rds:DescribeDBClusters",
        "s3:ListBuckets",
        "iam:GetAccountSummary",
        "elasticloadbalancing:DescribeLoadBalancers",
        "autoscaling:DescribeAutoScalingGroups"
      ],
      "Resource": "*"
    }
  ]
}
```

> **Note:** The `DirectAPIFallback` permissions are optional. Without them, usage will only be reported for quotas that have CloudWatch metrics.

## Configuration

### Config File

```yaml
cloud:
  aws:
    region: "us-east-1"
    profile: "production"
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `AWS_REGION` | AWS region |
| `AWS_PROFILE` | AWS named profile |

## Output

The output table columns:

| Column | Description |
|--------|-------------|
| SERVICE | AWS service name |
| QUOTA | Quota name |
| ALLOCATED | Current limit (may differ from default if increased) |
| USED | Current usage count/value |
| USAGE % | Usage as a percentage of allocated limit |
| ADJUSTABLE | Whether the quota can be increased via AWS Support |
| SOURCE | How usage was obtained: CloudWatch, API, or — (unknown) |

Usage percentage color coding:

- **Green**: < 50% usage — plenty of headroom
- **Blue**: 50-74% — monitor
- **Yellow**: 75-89% — approaching limits
- **Red**: 90%+ — action needed, request increase

### How Usage Is Determined

1. **CloudWatch metrics** (primary): The Service Quotas API provides CloudWatch metric references for many quotas. The toolkit queries CloudWatch `GetMetricStatistics` to fetch the latest value.
2. **Direct service API** (fallback): For quotas without CloudWatch metrics, the toolkit queries the service API directly (e.g., `DescribeInstances`, `ListBuckets`, `GetAccountSummary`). The SOURCE column shows which method was used.

## Use Cases

### Pre-deployment Capacity Check

Run before deploying new infrastructure to verify you have enough quota headroom:

```bash
sre-toolkit cloud quotas --service ec2 --region us-west-2
```

### Periodic Quota Monitoring

Add to a cron job or CI pipeline to catch approaching limits:

```bash
sre-toolkit cloud quotas --warn 80 -o json
```

### Multi-Region Audit

Check quotas across multiple regions:

```bash
for region in us-east-1 us-west-2 eu-west-1; do
  echo "=== $region ==="
  sre-toolkit cloud quotas --region "$region" --warn 75
done
```

### Request Quota Increases

When a quota shows high usage, request an increase through the AWS Console:
1. Go to **Service Quotas** in the AWS Console
2. Find the service and quota
3. Click **Request quota increase**

The "Adjustable" column indicates which quotas can be increased.

## Troubleshooting

| Issue | Cause | Fix |
|-------|-------|-----|
| `loading AWS config: no credentials` | No AWS creds configured | Set `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` or configure `~/.aws/credentials` |
| `AccessDeniedException` | Missing IAM permissions | Add `servicequotas:GetServiceQuota` and `servicequotas:ListServiceQuotas` to the IAM policy |
| All usage shows "N/A" | No CloudWatch metrics and no direct API permissions | Add `cloudwatch:GetMetricStatistics` and direct API permissions (see IAM section) |
| `UnrecognizedClientException` | Invalid or expired credentials | Refresh credentials or check profile |
