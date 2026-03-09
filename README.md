# SRE Toolkit

[![CI](https://github.com/devopssrepractice/sre-toolkit/actions/workflows/ci.yml/badge.svg)](https://github.com/devopssrepractice/sre-toolkit/actions/workflows/ci.yml)
[![Release](https://github.com/devopssrepractice/sre-toolkit/actions/workflows/release.yml/badge.svg)](https://github.com/devopssrepractice/sre-toolkit/actions/workflows/release.yml)
[![Docs](https://github.com/devopssrepractice/sre-toolkit/actions/workflows/docs.yml/badge.svg)](https://devopssrepractice.github.io/sre-toolkit/)
[![Go Report Card](https://goreportcard.com/badge/github.com/devopssrepractice/sre-toolkit)](https://goreportcard.com/report/github.com/devopssrepractice/sre-toolkit)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

**Open-source CLI tools for Site Reliability Engineering.** Eight production-ready utilities to help SRE and platform teams manage SLOs, error budgets, runbooks, incidents, cloud quotas, on-call schedules, and operational toil — all from the terminal.

## Tools

| Tool | Description |
|------|-------------|
| **SLO Calculator** | Define SLOs with Prometheus queries, calculate error budgets, burn rates, and generate alert rules |
| **Error Budget Reporter** | Automated SLO compliance dashboards, threshold-based alerts with Slack notifications |
| **Runbook Engine** | Execute operational runbooks with dry-run, approval gates, Docker sandbox isolation, and rollback |
| **Incident Commander** | Structured incident lifecycle — create, escalate, resolve, postmortems, with PagerDuty + Grafana + Slack integration |
| **Toil Tracker** | Log manual work, measure toil by category, identify automation opportunities, Slack threshold alerts |
| **Cloud FinOps** | AWS service quota monitoring with multi-region support and Slack breach alerts |
| **On-Call Viewer** | View on-call schedules from PagerDuty API or local config |
| **Metrics Exporter** | Self-observability — incident counts, SLO compliance trends, runbook execution stats |

## Quick Start

### Install

```bash
# Go install
go install github.com/devopssrepractice/sre-toolkit@latest

# Homebrew (coming soon)
# brew install devopssrepractice/tap/sre-toolkit

# Docker
docker pull ghcr.io/devopssrepractice/sre-toolkit:latest
```

### Initialize

```bash
sre-toolkit init
```

This creates a `.sre-toolkit.yaml` config with example SLO definitions and runbooks.

## Usage Examples

### SLO Calculator

```bash
# Calculate SLO status (offline mode — manual SLI input)
sre-toolkit slo calculate --service api-gateway --sli 99.95 --offline

# Calculate with live Prometheus metrics
sre-toolkit slo calculate --source prometheus

# Calculate burn rate from Prometheus
sre-toolkit slo burn-rate --service api-gateway --window 30d

# List all configured SLOs
sre-toolkit slo list

# Validate SLO definitions
sre-toolkit slo validate

# Generate Prometheus alert rules from SLO definitions
sre-toolkit slo generate-rules --output rules.yaml
```

### Error Budget Reporter

```bash
# Dashboard view of all error budgets
sre-toolkit budget status

# Generate a Markdown report
sre-toolkit budget report --format md

# Alert when budget falls below threshold
sre-toolkit budget alert --threshold 80
```

### Runbook Engine

```bash
# List available runbooks
sre-toolkit runbook list

# Dry-run a runbook
sre-toolkit runbook run restart-service --dry-run --param deployment=api --param namespace=production

# Execute a runbook (requires --allow-shell for shell steps)
sre-toolkit runbook run restart-service --allow-shell --param deployment=api

# Execute in Docker sandbox (network-isolated, read-only, resource-limited)
sre-toolkit runbook run restart-service --sandbox --param deployment=api

# Validate runbook definitions
sre-toolkit runbook validate
```

### Incident Commander

```bash
# Create a new incident (notifies Slack + PagerDuty + Grafana annotation)
sre-toolkit incident create --title "API latency spike" --severity P1 --commander "oncall@team.com"

# Escalate to PagerDuty
sre-toolkit incident escalate <id> --routing-key $PAGERDUTY_ROUTING_KEY

# Update severity
sre-toolkit incident update <id> --severity P2

# Resolve an incident (auto-resolves PagerDuty, annotates Grafana)
sre-toolkit incident resolve <id> --summary "Root cause: connection pool exhaustion"

# List all incidents
sre-toolkit incident list --status active

# View timeline
sre-toolkit incident timeline <id>

# Generate postmortem
sre-toolkit incident postmortem <id>
```

### Toil Tracker

```bash
# Log a toil entry
sre-toolkit toil log --category deployment --description "Manual config rollout" --duration 45m --automation partial

# Weekly report with category breakdown
sre-toolkit toil report --period weekly

# Report with Slack notification when toil exceeds threshold
sre-toolkit toil report --period weekly --notify --threshold 8h

# Analyze automation ROI
sre-toolkit toil analyze

# List configured categories
sre-toolkit toil categories
```

### Cloud FinOps (AWS)

```bash
# Check AWS service quotas in current region
sre-toolkit cloud quotas

# Multi-region quota check with Slack alerts for breaches
sre-toolkit cloud quotas --all-regions --notify

# List AWS service health status
sre-toolkit cloud services
```

### On-Call Viewer

```bash
# View current on-call schedule (PagerDuty API or local config)
sre-toolkit oncall
```

### Self-Observability Metrics

```bash
# Export toolkit usage metrics (incident counts, SLO trends, runbook executions)
sre-toolkit metrics
```

### Integration Health Check

```bash
# Verify all configured integrations are reachable
sre-toolkit integrations check
```

## Configuration

Create `.sre-toolkit.yaml` in your project root (or run `sre-toolkit init`):

```yaml
project:
  name: my-platform
  team: platform-engineering

slo:
  definitions_dir: ./slos

runbook:
  definitions_dir: ./runbooks
  allow_shell: false

integrations:
  prometheus:
    url: http://prometheus:9090
  grafana:
    url: http://grafana:3000
    token: ${GRAFANA_TOKEN}
  slack:
    webhook_url: ${SLACK_WEBHOOK_URL}
    default_channel: "#sre-alerts"
  pagerduty:
    routing_key: ${PAGERDUTY_ROUTING_KEY}
    api_token: ${PAGERDUTY_API_TOKEN}

cloud:
  aws:
    region: us-east-1
    profile: ""

oncall:
  schedules:
    - name: primary
      members:
        - name: Alice
          email: alice@team.com
        - name: Bob
          email: bob@team.com
```

## Integrations

| Integration | Used By | Purpose |
|-------------|---------|---------|
| **Prometheus** | SLO Calculator, Burn Rate | Query SLI metrics via PromQL for live SLO calculations |
| **Grafana** | Incident Commander, Budget Reporter | Create annotations for incidents, SLO breaches, and budget alerts |
| **Slack** | Incident, Budget, Toil, Cloud Quotas | Notifications for incidents, budget alerts, toil threshold, quota breaches |
| **PagerDuty** | Incident Commander, On-Call Viewer | Trigger/resolve incidents via Events API v2, fetch on-call schedules via REST API |
| **AWS** | Cloud FinOps | Service quota monitoring, usage tracking, multi-region scans |

## Output Formats

All commands support `--output` (`-o`) with three formats:

```bash
sre-toolkit slo list -o table   # Default, human-readable
sre-toolkit slo list -o json    # Machine-readable JSON
sre-toolkit slo list -o yaml    # YAML format
```

## Project Structure

```
├── cmd/                 # CLI commands (Cobra)
│   ├── root.go          # Root command, global flags
│   ├── oncall.go        # On-Call Viewer
│   ├── metrics.go       # Self-Observability Metrics
│   ├── integrations.go  # Integration health check
│   ├── slo/             # SLO Calculator + generate-rules
│   ├── budget/          # Error Budget Reporter
│   ├── runbook/         # Runbook Engine (sandbox support)
│   ├── incident/        # Incident Commander + escalate
│   ├── toil/            # Toil Tracker (--notify)
│   └── cloud/           # Cloud FinOps (AWS quotas)
├── internal/            # Private implementation
│   ├── slo/             # SLO math & models
│   ├── budget/          # Budget reporting
│   ├── runbook/         # Execution engine (Docker sandbox)
│   ├── incident/        # Incident lifecycle
│   ├── toil/            # Toil tracking & analysis
│   ├── cloud/aws/       # AWS SDK v2 quota client
│   ├── integrations/    # Prometheus, Grafana, Slack, PagerDuty clients
│   ├── storage/         # File-based persistence
│   └── tui/             # Charmbracelet TUI components
├── pkg/                 # Public types & output formatters
├── examples/            # Example configs and runbooks
├── slos/                # SLO definition YAML files
├── runbooks/            # Runbook definition YAML files
└── docs/                # Documentation (MkDocs source)
```

## Development

```bash
# Build
make build

# Test
make test

# Lint (requires golangci-lint)
make lint

# Docker build
make docker-build
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, coding standards, and PR guidelines.

## Documentation

Full documentation is available at **[devopssrepractice.github.io/sre-toolkit](https://devopssrepractice.github.io/sre-toolkit/)**.

- [Getting Started](https://devopssrepractice.github.io/sre-toolkit/getting-started/)
- [Configuration Reference](https://devopssrepractice.github.io/sre-toolkit/configuration/)
- [Architecture](https://devopssrepractice.github.io/sre-toolkit/architecture/)
- [Troubleshooting](https://devopssrepractice.github.io/sre-toolkit/troubleshooting/)

## Security

See [SECURITY.md](SECURITY.md) for vulnerability reporting guidelines.

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for release history.

## Roadmap

See [ROADMAP.md](ROADMAP.md) for planned features and releases.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
