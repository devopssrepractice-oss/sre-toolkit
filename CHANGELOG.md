# Changelog

All notable changes to SRE Toolkit will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.6.2] — 2026-03-11

### Fixed
- **Config audit** — `config audit` now performs real YAML validation against the config file instead of silently accepting malformed input
- **Strict structure checks** — Detects unknown top-level keys, scalar values where maps are expected, and type mismatches via `mapstructure.ErrorUnused`
- **Storage type validation** — Rejects invalid `storage.type` values; enforces `postgres.dsn` when storage is postgres

## [0.6.1] — 2026-03-10

### Fixed
- **Version banner** — Fixed double "v" prefix in `TopBanner()` display (`vv0.6.0` → `v0.6.0`)

## [0.6.0] — 2026-03-10

### Added

#### RBAC Enforcement
- **`RequirePermission()` guard** — Centralized permission check in `internal/cli/flags.go` with actor/enforcer state
- **`initRBAC()` bootstrap** — Reads `rbac.enabled`, `rbac.roles`, `rbac.assignments` from config on startup; resolves actor from `--actor` flag or `SRE_TOOLKIT_ACTOR` env var
- **All commands wired** — RBAC checks enforced across 20+ command handlers: incident (create/update/resolve/view/timeline/postmortem/escalate), runbook (run/list/validate), SLO (list/validate/calculate/dashboard/burn-rate/generate-rules), budget (status/report/alert), toil (log/report/analyze), cloud (quotas/services), and config (audit)

#### Multi-Provider Cloud Quotas
- **`--provider` flag** — `cloud quotas --provider azure|gcp|kubernetes` routes through the unified Provider factory
- **Generic quota display** — Tabular output with service, quota, limit, used, usage %, and region for all non-AWS providers

### Changed

#### Azure SDK Upgrade
- **`azidentity.DefaultAzureCredential`** — Replaced raw `http.Client` with official Azure SDK credential chain (supports env vars, managed identity, Azure CLI)
- **`azcore.TokenCredential`** — Bearer tokens acquired via SDK `GetToken()` with proper ARM scope
- **Testable client** — Added `newTestClient()` for dependency injection in tests

#### GCP SDK Upgrade
- **`google.golang.org/api/compute/v1`** — Replaced raw `http.Client` with official Compute Engine typed client
- **Application Default Credentials** — Authentication via ADC (`GOOGLE_APPLICATION_CREDENTIALS`, gcloud, metadata service)
- **`option.ClientOption` support** — `NewClient()` accepts variadic options for endpoint/auth override in tests

### Added (Tests)
- **Notification tests (21)** — `webhook_test.go` (7: HTTPS validation, TLS server, error handling), `dispatcher_test.go` (5: fan-out, partial failure, filtering), `templates_test.go` (9: incident/budget rendering, formatting)
- **Azure tests (7)** — SDK credential mock, httptest server, quota parsing, API errors, zero-limit edge case
- **GCP tests (7)** — `option.WithoutAuthentication()` + httptest, quota parsing, unsupported service, zero-limit
- **Kubernetes tests (8)** — `parseQuantity()` (all K8s suffixes: Ki/Mi/Gi/Ti/k/M/G/m), `parseResourceQuotas()` (multi-namespace JSON), `kubectlArgs()` builder

## [0.5.1] — 2026-03-09

### Fixed
- **Terraform provider parsing** — `extractProvider()` now correctly strips `]` from provider strings like `provider["registry.terraform.io/hashicorp/aws"]`
- **GoReleaser CI** — Upgraded `goreleaser-action` v5 → v6 for goreleaser v2 config compatibility
- **Docker CI permissions** — Added `contents: read` to docker job; set default workflow permissions to write for GHCR push
- **Dependency security** — Upgraded `golang.org/x/net` v0.38.0 → v0.51.0 (fixes GO-2026-4441, GO-2026-4440)

## [0.5.0] — 2026-03-09

### Added

#### Multi-Cloud Provider Framework
- **Unified Provider interface** — `Name()`, `CheckQuotas()`, `CheckService()`, `ListServices()` for all cloud providers
- **Provider factory** — `NewProvider("aws"|"azure"|"gcp"|"kubernetes", cfg)` with automatic dispatch
- **Azure adapter** — ARM API integration for compute/network resource quotas (8 services)
- **GCP adapter** — Compute Engine regional quota API integration (8 services)
- **Kubernetes adapter** — ResourceQuota parsing via kubectl with unit conversion (Ki/Mi/Gi/Ti)
- **AWS adapter** — Wraps existing AWS client into unified Provider interface

#### Terraform State Analysis
- **`terraform summary`** — Parse and display state file overview (resource count, provider distribution)
- **`terraform list`** — List all managed resources with `--type` filter
- **`terraform find <pattern>`** — Search resources by address pattern
- **S3 backend support** — Stub with guidance to use `terraform state pull` for remote states
- **JSON/YAML/table output** — All terraform commands support `--output` flag

## [0.4.0] — 2026-03-09

### Added

#### Enterprise Storage
- **PostgreSQL backend** — pgx/v5 with connection pooling, auto-migration (`kv_store` table), JSONB storage
- **Storage factory** — `NewStore(type, path, dsn)` dispatches to FileStore or PostgresStore
- **Extended config** — `PostgresConfig` with DSN, max connections

#### RBAC Engine
- **Permission-based access control** — 20 permission constants across 7 resource types
- **3 built-in roles** — admin (full access), operator (operational tasks), viewer (read-only)
- **Wildcard permissions** — `incident:*` grants all incident sub-permissions
- **CLI integration** — `--actor` flag and `SRE_TOOLKIT_ACTOR` env var

#### Webhook Notifications
- **Webhook notifier** — HTTPS-only delivery with custom headers and event filtering
- **Notification dispatcher** — Fan-out to multiple notifiers with best-effort delivery
- **Message templates** — Incident created/updated/resolved and budget alert formatters with severity colors

#### Multi-Cloud Config
- **Azure config** — Subscription ID, Tenant ID
- **GCP config** — Project, Region
- **Kubernetes config** — Kubeconfig path, Context

## [0.3.0] — 2026-03-09

### Added

#### Security Hardening — Critical
- Input validation for all user-facing enums (severity, status, automation potential) with typed validators
- Command injection prevention: shell metacharacter validation in runbook parameters (`; | & $ \` { }`)
- Path traversal prevention in FileStore with `sanitizeCollection()` and `sanitizeKey()`
- Path traversal prevention in runbook runner with name validation and path resolution
- SSRF protection: private/loopback IP blocking in HTTP runbook steps (10.0.0.0/8, 127.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16)
- Kubernetes step validation: only kubectl commands allowed, shell operators rejected
- Template injection prevention with safe Go template expansion
- Input length limits on all user strings (title: 200, description: 5000, notes: 10000)
- Dangerous command detection with warnings for `rm -rf /`, `curl | sh`, `chmod 777`, `dd if=`, etc.

#### Security Hardening — Medium
- **Audit logging** — Wired into incident create/update/resolve, runbook execute, toil log; stored in `~/.sre-toolkit/audit/`
- **URL validation** — HTTPS scheme enforcement in config and all integration clients
- **Hardened file permissions** — 0700 dirs, 0600 files for all stored data and audit logs
- **Markdown injection prevention** — Escaped table cells in postmortem generation
- **Config audit command** — `sre-toolkit config audit` checks file permissions, plaintext secrets in config, URL schemes

#### PagerDuty Integration
- Events API v2 client with Trigger, Acknowledge, and Resolve methods
- `incident escalate --id` command triggers PagerDuty alert + Slack notification + timeline entry
- Severity mapping: P1→critical, P2→error, P3→warning, P4→info
- Auto-resolve PagerDuty alert when incident is resolved via `incident resolve`
- PagerDuty on-call schedule API: `oncall` command queries live PagerDuty schedules
- PagerDuty health status shown in `integrations check`

#### Grafana Annotations (Wired)
- Incident create/update/resolve now posts Grafana timeline annotations automatically
- Annotations tagged with incident ID, severity, and action for dashboard filtering

#### Slack Notifications (Fully Wired)
- Incident create/update/resolve sends structured Slack messages with severity color-coding
- Error budget alert notifications via `budget alert --notify`
- AWS quota breach notifications via `cloud quotas --notify`
- Toil threshold notifications via `toil report --notify --threshold 40h`
- Incident escalation sends plain-text Slack message with full incident context

#### SLO Alert Rules Generator
- `slo generate-rules` outputs PrometheusRule CRD YAML
- Multi-window multi-burn-rate alerting: 4 windows (1h/5m 14.4x, 6h/30m 6x, 1d/2h 3x, 3d/6h 1x)
- Recording rules for error rates across all windows
- `--out` flag to write directly to file

#### Live Prometheus Integration
- `slo calculate` queries Prometheus for SLI metrics using `good_query` and `total_query` from SLO definitions
- `slo burn-rate` queries multi-window error rates from Prometheus with configurable range selectors
- `slo dashboard` fetches live SLI values from Prometheus for interactive display
- Graceful fallback to offline/demo values when Prometheus is not configured

#### Runbook Sandboxing
- `--sandbox` flag executes shell steps in Docker containers
- Security isolation: `--network none --read-only --memory 256m --cpus 0.5`
- `--sandbox-image` flag to specify custom container image (default: `alpine:latest`)
- Parameters passed as environment variables to sandbox container

#### On-Call Schedule Viewer
- `sre-toolkit oncall` command displays current on-call rotation
- Reads schedules from config file, `~/.sre-toolkit/oncall.json`, or PagerDuty REST API
- `--team` filter and `--week` offset for future scheduling
- PagerDuty integration shows escalation policy, level, schedule name, and shift end time

#### Self-Observability Metrics
- `sre-toolkit metrics` exports toolkit usage metrics in Prometheus exposition format
- Tracks: incidents (total/open/resolved), runbook executions, toil entries, SLO definitions, audit events
- `--format prometheus` for scraping, default table format for human viewing
- Runbook execution count derived from audit logs

#### Multi-Region AWS Quotas
- `--all-regions` flag queries 10 AWS regions (us-east-1, us-west-2, eu-west-1, eu-central-1, ap-southeast-1, ap-northeast-1, ap-south-1, sa-east-1, ca-central-1, us-east-2)
- REGION column added to output when all-regions is active
- `--notify` flag sends Slack alert listing all quota breaches above threshold

#### Other Features
- `--log-format json` global persistent flag for structured JSON log output
- Budget report JSON output now uses `json.Marshal()` for valid JSON serialization

#### Testing & CI
- Fuzz tests: `FuzzExpandTemplate`, `FuzzValidateShellParam`, `FuzzValidateShellCommand`
- Security unit tests for shell injection, path traversal, enum validation, dangerous command detection
- `gosec` static analysis scanner added to CI pipeline
- Coverage threshold enforcement (50% minimum) with `covermode=atomic`
- Makefile targets: `security-gosec`, `security-trivy`, `test-fuzz`, `coverage-check`

### Fixed
- Budget report `--format json` was outputting Go struct representation instead of valid JSON
- Test matrices updated to include `escalate` and `generate-rules` subcommands

## [0.2.0] — 2025-06-15

### Added

#### AWS FinOps Cloud Module
- `cloud quotas` command — check AWS Service Quotas for 10 services (EC2, VPC, ELB, EBS, Lambda, RDS, S3, IAM, Auto Scaling, CloudWatch)
- `cloud services` command — list supported AWS services and tracked quotas
- Color-coded usage percentage output (green/blue/yellow/red)
- Filters: `--service`, `--warn`, `--region`, `--profile`
- JSON/YAML/table output formats

#### Integration Health Check
- `integrations check` command — verify Prometheus, Grafana, Slack connectivity
- Reports passed/failed/skipped status per integration

#### Custom TUI Help System
- Lipgloss-styled help and usage output for all commands
- Purple headings, cyan commands, green flags, styled examples
- Replaces default Cobra plain-text help across the entire CLI

#### Documentation
- Complete MkDocs Material documentation site with 12 pages
- Tool guides for all 6 tools (SLO, Budget, Runbook, Incident, Toil, Cloud)
- Integration guides (Prometheus, Grafana, Slack)
- Configuration reference, architecture overview, troubleshooting
- GitHub Pages auto-deploy workflow

#### Community & Governance
- SECURITY.md — vulnerability reporting policy
- CODE_OF_CONDUCT.md — Contributor Covenant v2.1
- ROADMAP.md — planned releases through v1.0
- GitHub Issue Templates (bug report, feature request)
- Pull Request template
- Dependabot configuration (Go modules, Actions, Docker)

#### Security Hardening
- `govulncheck` added to CI pipeline
- SBOM generation (SPDX) in GoReleaser
- Shell command validation warnings in runbook engine
- `make security` target for local vulnerability scanning

### Changed
- Added `Example` fields to all commands that were missing them (9 commands)
- CI workflow now requires security scan before building

## [0.1.0] — 2026-03-08

### Added

#### SLO Calculator
- Define SLOs via YAML with Prometheus PromQL queries
- Calculate SLO status from live metrics or offline (`--offline --sli-value`)
- Multi-window burn rate analysis with severity classification
- SLO definition validation with best-practice checks
- Interactive TUI dashboard with keyboard navigation (`slo dashboard`)

#### Error Budget Reporter
- Real-time error budget status with trend indicators (↑ improving, → stable, ↓ declining)
- Markdown and JSON report generation
- Configurable alert thresholds with Slack notification support

#### Runbook Engine
- YAML-based runbook definitions with parameters, steps, and rollback
- Step types: `shell` (command execution), `manual` (approval gates)
- Dry-run mode for safe previewing
- Shell execution safety (`--allow-shell` required)
- Runbook validation with detailed error reporting

#### Incident Commander
- Full incident lifecycle: create → investigate → mitigate → resolve
- Timeline tracking with timestamped events
- Postmortem generation with Glamour-rendered markdown
- Interactive incident viewer TUI (`incident view`)

#### Toil Tracker
- Log operational toil with categories, duration, and automation potential
- Weekly/monthly reports with distribution visualization
- Automation ROI analysis with annual savings estimates
- 7 built-in categories: deployment, monitoring, capacity, access-management, incident-response, config-changes, on-call

#### Integrations
- **Prometheus:** Live PromQL queries with basic auth and bearer token support
- **Grafana:** Dashboard annotations for incidents and SLO breaches
- **Slack:** Webhook notifications for incidents, status updates, and budget alerts

#### CLI & TUI
- Charmbracelet TUI: lipgloss styling, bubbletea interactive dashboards, glamour markdown rendering
- Custom styled `--help` output across all commands with purple/cyan theme
- Output formats: table (styled), JSON, YAML
- Verbose mode (`-v`) with structured logging via charmbracelet/log

#### Infrastructure
- CI/CD with GitHub Actions (test, lint, multi-platform build)
- GoReleaser for automated releases with checksums
- Multi-platform binaries: linux/darwin/windows × amd64/arm64
- Docker image published to ghcr.io
- Makefile for local development workflow

[Unreleased]: https://github.com/devopssrepractice/sre-toolkit/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/devopssrepractice/sre-toolkit/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/devopssrepractice/sre-toolkit/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/devopssrepractice/sre-toolkit/releases/tag/v0.1.0
