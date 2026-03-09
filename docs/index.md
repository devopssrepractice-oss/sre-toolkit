# SRE Toolkit

**Open-source CLI tools for Site Reliability Engineering.**

Eight production-ready utilities to help SRE and platform teams manage SLOs, error budgets, runbooks, incidents, cloud quotas, on-call schedules, and operational toil — all from the terminal.

## Tools

| Tool | Description |
|------|-------------|
| [SLO Calculator](tools/slo-calculator.md) | Define SLOs with Prometheus queries, calculate error budgets, burn rates, and generate alert rules |
| [Error Budget Reporter](tools/error-budget.md) | Automated SLO compliance dashboards, threshold-based alerts with Slack notifications |
| [Runbook Engine](tools/runbook-engine.md) | Execute operational runbooks with dry-run, approval gates, Docker sandbox isolation, and rollback |
| [Incident Commander](tools/incident-commander.md) | Structured incident lifecycle — create, escalate, resolve, postmortems, with PagerDuty + Grafana + Slack |
| [Toil Tracker](tools/toil-tracker.md) | Log manual work, measure toil by category, Slack threshold alerts, identify automation opportunities |
| [Cloud FinOps](tools/cloud-quotas.md) | AWS service quota monitoring with multi-region support and Slack breach alerts |
| On-Call Viewer | View on-call schedules from PagerDuty REST API or local configuration |
| Metrics Exporter | Self-observability — incident counts, SLO compliance trends, runbook execution stats |

## Quick Links

- [Getting Started](getting-started.md) — Installation and first steps
- [Configuration](configuration.md) — Full `.sre-toolkit.yaml` reference
- **Integrations:** [Prometheus](integrations/prometheus.md) · [Grafana](integrations/grafana.md) · [Slack](integrations/slack.md) · [PagerDuty](integrations/pagerduty.md)
- [Production Deployment Guide](guides/production-deployment.md) — Running in a real production environment
- [Architecture](architecture.md) — Package structure and design
- [Troubleshooting](troubleshooting.md) — Common issues and solutions
- [Contributing](https://github.com/devopssrepractice/sre-toolkit/blob/main/CONTRIBUTING.md)
- [Roadmap](https://github.com/devopssrepractice/sre-toolkit/blob/main/ROADMAP.md)

## Why SRE Toolkit?

- **Terminal-first** — Charmbracelet TUI with styled help, interactive dashboards, and glamour markdown
- **Prometheus-native** — SLOs defined with PromQL, live metric fetching, auto-generated alert rules
- **Deeply integrated** — PagerDuty escalation, Grafana annotations, Slack notifications, AWS quotas all wired
- **Incident workflow** — Structured lifecycle from detection to postmortem with automated notifications
- **Automation-aware** — Toil tracking with ROI analysis to justify automation investment
- **Production-hardened** — Input validation, Docker sandbox for runbooks, audit logging, structured JSON logs
- **Single binary** — Go binary with zero runtime dependencies, runs on Linux/macOS/Windows
