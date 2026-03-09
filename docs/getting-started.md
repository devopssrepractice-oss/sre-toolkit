# Getting Started

## Installation

### Go Install (Recommended)

```bash
go install github.com/devopssrepractice/sre-toolkit@latest
```

Requires Go 1.22+.

### Binary Releases

Download pre-built binaries from the [GitHub Releases](https://github.com/devopssrepractice/sre-toolkit/releases) page.

```bash
# Linux (amd64)
curl -Lo sre-toolkit https://github.com/devopssrepractice/sre-toolkit/releases/latest/download/sre-toolkit_linux_amd64
chmod +x sre-toolkit
sudo mv sre-toolkit /usr/local/bin/

# macOS (Apple Silicon)
curl -Lo sre-toolkit https://github.com/devopssrepractice/sre-toolkit/releases/latest/download/sre-toolkit_darwin_arm64
chmod +x sre-toolkit
sudo mv sre-toolkit /usr/local/bin/
```

### Docker

```bash
docker pull ghcr.io/devopssrepractice/sre-toolkit:latest
docker run --rm ghcr.io/devopssrepractice/sre-toolkit version
```

Mount your config and SLO definitions:

```bash
docker run --rm \
  -v $(pwd)/.sre-toolkit.yaml:/app/.sre-toolkit.yaml \
  -v $(pwd)/slos:/app/slos \
  ghcr.io/devopssrepractice/sre-toolkit slo list
```

## Initialize a Project

```bash
sre-toolkit init
```

This creates:

- `.sre-toolkit.yaml` — Configuration file
- `slos/` — Directory for SLO definitions
- `runbooks/` — Directory for operational runbooks

## First Steps

### 1. Define Your First SLO

Create `slos/api.yaml`:

```yaml
slos:
  - name: api-availability
    service: api-gateway
    sli:
      type: availability
      good_query: "sum(rate(http_requests_total{code=~\"2..\"}[5m]))"
      total_query: "sum(rate(http_requests_total[5m]))"
    target: 99.9
    window: 30d
```

### 2. List and Validate SLOs

```bash
sre-toolkit slo list
sre-toolkit slo validate
```

### 3. Calculate SLO Status

```bash
# Offline mode (manual SLI value)
sre-toolkit slo calculate --offline --sli-value 99.95

# With Prometheus configured
sre-toolkit slo calculate
```

### 4. Check Error Budget

```bash
sre-toolkit budget status
sre-toolkit budget report --format md
```

### 5. Create Your First Incident

```bash
sre-toolkit incident create --title "API Gateway 5xx spike" --severity P1
sre-toolkit incident list
```

### 6. Open Interactive Dashboards

```bash
sre-toolkit slo dashboard     # Interactive SLO dashboard
sre-toolkit incident view     # Interactive incident viewer
```

## Configuration

See the full [Configuration Reference](configuration.md) for all options.

Quick example `.sre-toolkit.yaml`:

```yaml
slo:
  definitions_dir: ./slos

runbook:
  directory: ./runbooks
  allow_shell: false

prometheus:
  url: http://localhost:9090

slack:
  webhook_url: ${SLACK_WEBHOOK_URL}
```

## Output Formats

All commands support multiple output formats:

```bash
sre-toolkit slo list -o table   # Default — styled terminal table
sre-toolkit slo list -o json    # JSON for scripting
sre-toolkit slo list -o yaml    # YAML for readability
```

## Connect Integrations

### 1. Prometheus (SLO Data Source)

```bash
export SRE_TOOLKIT_PROMETHEUS_URL="http://prometheus:9090"
sre-toolkit slo calculate --source prometheus
```

### 2. Grafana (Annotations)

```bash
export SRE_TOOLKIT_GRAFANA_URL="http://grafana:3000"
export SRE_TOOLKIT_GRAFANA_TOKEN="glsa_..."
# Annotations are auto-created on incident create/resolve and budget breaches
```

### 3. Slack (Notifications)

```bash
export SRE_TOOLKIT_SLACK_WEBHOOK_URL="https://hooks.slack.com/services/T.../B.../..."
sre-toolkit budget alert --threshold 20   # Slack alert if budget < 20%
```

### 4. PagerDuty (Escalation + On-Call)

```bash
export SRE_TOOLKIT_PAGERDUTY_ROUTING_KEY="R0..."      # Events API v2
export SRE_TOOLKIT_PAGERDUTY_API_TOKEN="u+..."         # REST API (on-call)
sre-toolkit incident escalate INC-001                   # Triggers PagerDuty alert
sre-toolkit oncall                                      # Shows on-call schedule
```

### 5. AWS (Cloud Quotas)

```bash
export AWS_PROFILE="production"
sre-toolkit cloud quotas --all-regions --notify
```

### 6. Verify All Integrations

```bash
sre-toolkit integrations check
```

## What's Next?

- [SLO Calculator Guide](tools/slo-calculator.md) — Deep dive into SLO definitions and PromQL
- [Integrations](integrations/prometheus.md) — Connect to Prometheus, Grafana, Slack, and PagerDuty
- [Production Deployment Guide](guides/production-deployment.md) — Run the toolkit in a real production environment
- [Architecture](architecture.md) — Understand the codebase for contributing
