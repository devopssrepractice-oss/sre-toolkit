# Configuration Reference

SRE Toolkit is configured via `.sre-toolkit.yaml` in your project root or `~/.sre-toolkit/config.yaml` globally.

Configuration can also be set via environment variables with the `SRE_TOOLKIT_` prefix.

## Full Reference

```yaml
# ── SLO Configuration ────────────────────────────────────────────────────────
slo:
  # Directory containing SLO definition YAML files
  definitions_dir: ./slos

# ── Runbook Configuration ────────────────────────────────────────────────────
runbook:
  # Directory containing runbook YAML files
  directory: ./runbooks
  # Allow shell command execution (default: false for safety)
  allow_shell: false
  # Enable Docker sandbox for shell steps (network-isolated, read-only fs, resource-limited)
  sandbox: false

# ── Storage Configuration ────────────────────────────────────────────────────
storage:
  # Storage backend type (currently only "file" is supported)
  type: file
  # Storage directory for incidents, toil entries, etc.
  path: ~/.sre-toolkit/data

# ── Prometheus Integration ───────────────────────────────────────────────────
prometheus:
  # Prometheus server URL
  url: http://localhost:9090
  # Query timeout
  timeout: 30s
  # Authentication (optional)
  username: ""
  password: ""
  # Bearer token authentication (alternative to basic auth)
  token: ""

# ── Grafana Integration ──────────────────────────────────────────────────────
grafana:
  # Grafana server URL
  url: http://localhost:3000
  # Service account token (API keys are deprecated)
  token: ${GRAFANA_TOKEN}

# ── Slack Integration ────────────────────────────────────────────────────────
slack:
  # Incoming webhook URL
  webhook_url: ${SLACK_WEBHOOK_URL}

# ── PagerDuty Integration ───────────────────────────────────────────────────
pagerduty:
  # Events API v2 routing key (for triggering/resolving incidents)
  routing_key: ${PAGERDUTY_ROUTING_KEY}
  # REST API token (for on-call schedule queries)
  api_token: ${PAGERDUTY_API_TOKEN}

# ── AWS Cloud Configuration ──────────────────────────────────────────────────
cloud:
  aws:
    # AWS region (default: from AWS config or us-east-1)
    region: us-east-1
    # AWS named profile (uses standard credential chain)
    profile: ""

# ── On-Call Configuration ────────────────────────────────────────────────────
# Used as fallback when PagerDuty API is not configured
oncall:
  schedules:
    - name: primary
      members:
        - name: Alice
          email: alice@team.com
        - name: Bob
          email: bob@team.com
    - name: secondary
      members:
        - name: Charlie
          email: charlie@team.com

# ── Logging ──────────────────────────────────────────────────────────────────
logging:
  # Log format: "text" (default, styled TUI output) or "json" (structured JSON)
  format: text
```

## Environment Variables

Any configuration value can be set via environment variables:

| Config Key | Environment Variable |
|------------|---------------------|
| `prometheus.url` | `SRE_TOOLKIT_PROMETHEUS_URL` |
| `prometheus.username` | `SRE_TOOLKIT_PROMETHEUS_USERNAME` |
| `prometheus.password` | `SRE_TOOLKIT_PROMETHEUS_PASSWORD` |
| `prometheus.token` | `SRE_TOOLKIT_PROMETHEUS_TOKEN` |
| `grafana.url` | `SRE_TOOLKIT_GRAFANA_URL` |
| `grafana.token` | `SRE_TOOLKIT_GRAFANA_TOKEN` |
| `slack.webhook_url` | `SRE_TOOLKIT_SLACK_WEBHOOK_URL` |
| `pagerduty.routing_key` | `SRE_TOOLKIT_PAGERDUTY_ROUTING_KEY` |
| `pagerduty.api_token` | `SRE_TOOLKIT_PAGERDUTY_API_TOKEN` |
| `cloud.aws.region` | `SRE_TOOLKIT_CLOUD_AWS_REGION` |
| `cloud.aws.profile` | `SRE_TOOLKIT_CLOUD_AWS_PROFILE` |

You can also use `${ENV_VAR}` syntax directly in the YAML config file.

## Config Precedence

1. Command-line flags (highest priority)
2. Environment variables (`SRE_TOOLKIT_*`)
3. `.sre-toolkit.yaml` in current directory
4. `~/.sre-toolkit/config.yaml`
5. Default values (lowest priority)

## Global Flags

These flags are available on all commands:

| Flag | Description | Default |
|------|-------------|---------|
| `--config` | Path to config file | `.sre-toolkit.yaml` |
| `-o, --output` | Output format: `table`, `json`, `yaml` | `table` |
| `-v, --verbose` | Enable verbose logging | `false` |
| `--log-format` | Log format: `text` or `json` (structured) | `text` |

## Command-Specific Flags

### Runbook Engine

| Flag | Description | Default |
|------|-------------|---------|
| `--sandbox` | Execute shell steps inside a Docker container (network-isolated, read-only, resource-limited) | `false` |
| `--allow-shell` | Allow shell command execution | `false` |
| `--dry-run` | Preview steps without executing | `false` |

### Toil Tracker

| Flag | Description | Default |
|------|-------------|---------|
| `--notify` | Send Slack notification when toil exceeds threshold | `false` |
| `--threshold` | Duration threshold for Slack notification (e.g., `8h`, `4h30m`) | `8h` |

### Cloud FinOps

| Flag | Description | Default |
|------|-------------|---------|
| `--all-regions` | Check quotas across all AWS regions | `false` |
| `--notify` | Send Slack alert when quota usage exceeds 80% | `false` |

### Incident Commander

| Flag | Description | Default |
|------|-------------|---------|
| `--routing-key` | PagerDuty routing key for escalation | from config |

## Secrets Management

**Never commit secrets to source control.**

Recommended approaches:

### Environment Variables

```bash
export SLACK_WEBHOOK_URL="https://hooks.slack.com/services/T.../B.../..."
export GRAFANA_TOKEN="glsa_..."
sre-toolkit budget alert --threshold 80
```

### dotenv Files

Create a `.env` file (add to `.gitignore`):

```
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/T.../B.../...
GRAFANA_TOKEN=glsa_...
```

```bash
source .env && sre-toolkit budget alert --threshold 80
```

### CI/CD Secrets

In GitHub Actions:

```yaml
env:
  SRE_TOOLKIT_SLACK_WEBHOOK_URL: ${{ secrets.SLACK_WEBHOOK_URL }}
  SRE_TOOLKIT_PROMETHEUS_URL: ${{ secrets.PROMETHEUS_URL }}
```
