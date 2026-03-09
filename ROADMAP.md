# SRE Toolkit Roadmap

This document outlines planned features and improvements for the SRE Toolkit.

## Legend
- 🟢 Released
- 🔵 In Progress
- ⚪ Planned
- 🔴 Under Consideration

---

## v0.1.0 — Foundation (Released)

🟢 SLO Calculator with burn rate analysis
🟢 Error Budget Reporter with trend indicators
🟢 Runbook Engine with shell execution and approval gates
🟢 Incident Commander with timeline and postmortem
🟢 Toil Tracker with automation ROI analysis
🟢 Prometheus, Grafana, Slack integrations
🟢 Charmbracelet TUI (lipgloss, bubbletea, glamour)
🟢 CI/CD with GitHub Actions + GoReleaser
🟢 Multi-platform builds + Docker

---

## v0.2.0 — Cloud & FinOps (Released)

🟢 **AWS Quota Checker** — Monitor service limits across EC2, VPC, ELB, EBS, Lambda, RDS, S3, IAM, Auto Scaling
🟢 **Multi-region support** — `--all-regions` flag queries 10 AWS regions in a single pass
🟢 **Slack alerts for quota breaches** — `--notify` flag sends Slack notifications when usage exceeds thresholds
🟢 **Integration health check** — `sre-toolkit integrations check` verifies Prometheus, Grafana, Slack, AWS, PagerDuty connectivity

---

## v0.3.0 — Security Hardening & Integration Wiring (Released)

### Security (Phase 1 — Critical)
🟢 **Input validation** — Enum validation for severity, status, automation_potential; length limits on all user strings
🟢 **Command injection prevention** — Shell metacharacter validation in runbook parameters
🟢 **Path traversal prevention** — `sanitizeCollection()` + `sanitizeKey()` in FileStore; runbook path validation
🟢 **SSRF protection** — Block private/loopback IPs in HTTP runbook steps
🟢 **Kubernetes step validation** — Only kubectl commands allowed, shell metacharacters rejected
🟢 **Template injection prevention** — Safe Go template expansion in runbook engine
🟢 **Dangerous command detection** — Warnings for `rm -rf /`, `curl | sh`, `chmod 777`, etc.

### Security (Phase 2 — Medium)
🟢 **Audit logging** — Wired into incident create/update/resolve, runbook execute, toil log
🟢 **URL validation** — HTTPS scheme enforcement in config and integration clients
🟢 **Hardened file permissions** — 0700 dirs, 0600 files for all stored data
🟢 **Markdown injection prevention** — Escaped table cells in postmortem generation
🟢 **Config audit command** — `sre-toolkit config audit` checks file perms, plaintext secrets, URL schemes

### Integration Wiring
🟢 **Live Prometheus SLO queries** — `slo calculate`, `slo burn-rate`, `slo dashboard` query Prometheus when configured
🟢 **Grafana annotations** — Incident create/update/resolve posts Grafana timeline annotations
🟢 **Slack notifications** — Incident lifecycle, budget alerts, quota breaches, toil thresholds, and escalation
🟢 **PagerDuty integration** — Events API v2 trigger/acknowledge/resolve via `incident escalate`
🟢 **PagerDuty auto-resolve** — Resolving an incident auto-resolves the PagerDuty alert
🟢 **PagerDuty in integrations check** — Shows routing key status alongside other services

### New Features
🟢 **SLO alert rules generator** — `slo generate-rules` outputs PrometheusRule CRD YAML with multi-window burn rate alerting
🟢 **Incident escalation** — `incident escalate --id` triggers PagerDuty + Slack, adds timeline entry
🟢 **Runbook sandboxing** — `--sandbox` runs shell steps in Docker containers with `--network none --read-only --memory 256m`
🟢 **On-call schedule viewer** — `oncall` command reads from config, local JSON, or PagerDuty REST API
🟢 **Self-observability metrics** — `metrics` command exports incident/runbook/toil/SLO/audit counts in Prometheus exposition format
🟢 **Structured JSON logging** — `--log-format json` global flag for machine-readable log output
🟢 **Toil threshold Slack alerts** — `toil report --notify --threshold 40h` sends Slack when toil exceeds limit
🟢 **Runbook execution metrics** — `metrics` command counts runbook executions from audit logs

### Testing & CI
🟢 **Fuzz tests** — FuzzExpandTemplate, FuzzValidateShellParam, FuzzValidateShellCommand
🟢 **Security unit tests** — Shell injection, path traversal, enum validation, dangerous command detection
🟢 **gosec scanner** — Added to CI pipeline
🟢 **Coverage threshold** — 50% minimum enforced in CI with `covermode=atomic`
🟢 **Makefile targets** — `security-gosec`, `security-trivy`, `test-fuzz`, `coverage-check`

---

## v0.4.0 — Enterprise Features (Released)

🟢 **PostgreSQL storage backend** — `storage.type: postgres` with pgx/v5, auto-migration, connection pooling
🟢 **Storage factory pattern** — `NewStore()` dispatches to FileStore or PostgresStore based on config
🟢 **RBAC engine** — Role-based access control with admin/operator/viewer roles, wildcard permissions
🟢 **RBAC CLI integration** — `--actor` flag, permission checks on commands
🟢 **Webhook delivery** — Generic HTTPS webhook notifier with configurable headers and event filters
🟢 **Notification dispatcher** — Fan-out events to multiple notifiers (Slack, PagerDuty, webhooks)
🟢 **Notification templates** — Formatted incident/budget alert messages with severity colors and emoji
🟢 **Extended configuration** — PostgresConfig, NotificationsConfig, RBACConfig, multi-cloud CloudConfig

---

## v0.5.0 — Multi-Cloud (Released)

🟢 **Cloud provider interface** — Generic `Provider` with `CheckQuotas()`, `CheckService()`, `ListServices()`
🟢 **Provider factory** — `NewProvider("aws"|"azure"|"gcp"|"kubernetes", cfg)` creates the right backend
🟢 **Azure quota checking** — ARM API for compute and network usage/limits
🟢 **GCP quota checking** — Compute Engine regional quota monitoring
🟢 **Kubernetes resource quotas** — Cluster-wide ResourceQuota monitoring via kubectl
🟢 **Terraform state analysis** — `terraform summary`, `terraform list`, `terraform find` commands
🟢 **Terraform local backend** — Parse `.tfstate` files, extract resources by provider/module
🟢 **AWS adapter** — Wraps existing AWS client to implement unified Provider interface

---

## v1.0.0 — Production Ready

🔴 **Homebrew tap** — `brew install sre-toolkit`
🔴 **Plugin system** — Extend with custom integrations
🔴 **Web dashboard** — Optional browser-based UI
🔴 **Team collaboration** — Shared incident management with concurrent access
🔴 **SLO recommendation engine** — Suggest targets based on historical data

---

## Contributing

Want to help prioritize or implement a feature? See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines, or open a [feature request](https://github.com/devopssrepractice/sre-toolkit/issues/new?template=feature_request.md).
