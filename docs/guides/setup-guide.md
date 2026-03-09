# Integration Setup Guide

This guide walks you through configuring SRE Toolkit to connect to your monitoring stack and cloud providers.

## Quick Start — Interactive Wizard

The fastest way to configure all integrations:

```bash
sre-toolkit setup
```

The wizard prompts for each integration, tests connectivity, and saves the config to `.sre-toolkit.yaml`.

## Manual Configuration

Create or edit `.sre-toolkit.yaml` in your project root (or `~/.sre-toolkit/`).

### Prometheus

```yaml
integrations:
  prometheus:
    url: http://prometheus:9090
    timeout: 30s

    # Option 1: Bearer token (recommended for production)
    token: ${PROMETHEUS_TOKEN}

    # Option 2: Basic auth
    # username: admin
    # password: ${PROMETHEUS_PASSWORD}
```

**Auth methods:**

| Method | Config Fields | Use When |
|--------|--------------|----------|
| None | `url` only | Prometheus has no auth (dev/local) |
| Bearer Token | `url` + `token` | OAuth2/OIDC proxy in front of Prometheus |
| Basic Auth | `url` + `username` + `password` | Built-in basic auth or reverse proxy |

**Environment variables:**

```bash
export SRE_TOOLKIT_INTEGRATIONS_PROMETHEUS_URL=http://prometheus:9090
export SRE_TOOLKIT_INTEGRATIONS_PROMETHEUS_TOKEN=your-token
```

### Grafana

```yaml
integrations:
  grafana:
    url: http://grafana:3000
    token: ${GRAFANA_TOKEN}
```

Create a service account in Grafana: **Administration → Users and access → Service accounts → Add service account** (Editor role minimum). Then add a token under the **Tokens** tab.

**Environment variable:**

```bash
export SRE_TOOLKIT_INTEGRATIONS_GRAFANA_TOKEN=your-service-account-token
```

### Slack

```yaml
integrations:
  slack:
    webhook_url: ${SLACK_WEBHOOK_URL}
    default_channel: "#sre-alerts"
```

Create a webhook at [Slack Incoming Webhooks](https://api.slack.com/messaging/webhooks):
1. Go to your Slack workspace settings
2. Create a new app (or use an existing one)
3. Enable **Incoming Webhooks**
4. Add a webhook to a channel
5. Copy the webhook URL

**Environment variable:**

```bash
export SRE_TOOLKIT_INTEGRATIONS_SLACK_WEBHOOK_URL=https://hooks.slack.com/services/...
```

### AWS

AWS credentials are **never stored** in `.sre-toolkit.yaml`. Only the region and profile are configured:

```yaml
cloud:
  aws:
    region: us-east-1
    profile: production  # optional
```

The toolkit uses the standard AWS SDK v2 credential chain:

| Priority | Source | Details |
|----------|--------|---------|
| 1 | Environment variables | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` |
| 2 | Shared credentials file | `~/.aws/credentials` |
| 3 | Config file profile | `~/.aws/config` with `--profile` flag |
| 4 | EC2 Instance Metadata | IAM role when running on EC2 |
| 5 | ECS Container Credentials | Task role when running in ECS |

**Quick setup:**

```bash
# Option A: Environment variables
export AWS_ACCESS_KEY_ID=AKIA...
export AWS_SECRET_ACCESS_KEY=...
export AWS_REGION=us-east-1

# Option B: AWS CLI (creates ~/.aws/credentials)
aws configure --profile sre-toolkit

# Option C: SSO
aws sso login --profile sre-toolkit
```

**IAM permissions required:**

- `servicequotas:GetServiceQuota` — read quota limits
- `servicequotas:ListServiceQuotas` — list all quotas for a service
- `cloudwatch:GetMetricStatistics` — read usage metrics
- `sts:GetCallerIdentity` — verify identity in setup/health check
- Direct API read permissions (optional, for usage fallback):
  `ec2:Describe*`, `lambda:GetAccountSettings`, `rds:Describe*`,
  `s3:ListBuckets`, `iam:GetAccountSummary`, `elasticloadbalancing:Describe*`,
  `autoscaling:Describe*`

## Verifying Configuration

After setup, verify all integrations:

```bash
sre-toolkit integrations check
```

This will show:
- **Prometheus**: Connects and shows auth method (none/bearer/basic)
- **Grafana**: Connects and shows auth method (none/service-account-token)
- **Slack**: Confirms webhook is configured
- **AWS**: Verifies credentials via `STS GetCallerIdentity`, shows account ID and region

## Configuration Precedence

Settings are resolved in this order (highest priority first):

1. **CLI flags** (`--region us-west-2`)
2. **Environment variables** (`SRE_TOOLKIT_CLOUD_AWS_REGION`)
3. **Local config** (`.sre-toolkit.yaml` in current directory)
4. **Global config** (`~/.sre-toolkit/.sre-toolkit.yaml`)
5. **Defaults**

## Security Best Practices

- **Never commit credentials** to `.sre-toolkit.yaml`. Use `${ENV_VAR}` references.
- Add `.sre-toolkit.yaml` to `.gitignore` if it contains environment-specific settings.
- Use **IAM roles** instead of long-lived credentials when running in AWS.
- For Prometheus/Grafana, prefer **service account tokens** with expiration over static passwords.
- Rotate API keys and tokens regularly.
