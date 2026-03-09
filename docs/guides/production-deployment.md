# Production Deployment Guide

This guide covers how to deploy and operate the SRE Toolkit in a real production environment — from installation through integration setup, daily workflows, automated monitoring, and Kubernetes deployment.

## Prerequisites

| Requirement | Version | Purpose |
|-------------|---------|---------|
| Go | 1.22+ | Build from source |
| Docker | 20.10+ | Runbook sandbox execution |
| Prometheus | 2.x | SLI metric source for SLO calculations |
| Grafana | 9.x+ | Dashboard annotations |
| Slack workspace | — | Alert notifications |
| PagerDuty account | — | Incident escalation + on-call |
| AWS account | — | Cloud quota monitoring |

Not all integrations are required. Configure only what your team uses.

## Installation

### Option 1: Go Install

```bash
go install github.com/devopssrepractice/sre-toolkit@latest
```

### Option 2: Binary Release

```bash
# Linux amd64
curl -Lo /usr/local/bin/sre-toolkit \
  https://github.com/devopssrepractice/sre-toolkit/releases/latest/download/sre-toolkit_linux_amd64
chmod +x /usr/local/bin/sre-toolkit
```

### Option 3: Docker

```bash
docker pull ghcr.io/devopssrepractice/sre-toolkit:latest
```

### Verify Installation

```bash
sre-toolkit version
```

## Configuration

### 1. Initialize Project

```bash
mkdir -p /opt/sre-toolkit && cd /opt/sre-toolkit
sre-toolkit init
```

### 2. Production Config File

Create `/opt/sre-toolkit/.sre-toolkit.yaml`:

```yaml
project:
  name: production-platform
  team: platform-engineering

slo:
  definitions_dir: ./slos

runbook:
  directory: ./runbooks
  allow_shell: false
  sandbox: true          # Docker sandbox for safety

storage:
  type: file
  path: /var/lib/sre-toolkit/data

prometheus:
  url: http://prometheus.monitoring.svc:9090
  token: ${PROMETHEUS_TOKEN}

grafana:
  url: http://grafana.monitoring.svc:3000
  token: ${GRAFANA_TOKEN}

slack:
  webhook_url: ${SLACK_WEBHOOK_URL}

pagerduty:
  routing_key: ${PAGERDUTY_ROUTING_KEY}
  api_token: ${PAGERDUTY_API_TOKEN}

cloud:
  aws:
    region: us-east-1
    profile: production

oncall:
  schedules:
    - name: primary
      members:
        - name: Alice Wang
          email: alice@company.com
        - name: Bob Chen
          email: bob@company.com
    - name: secondary
      members:
        - name: Charlie Kumar
          email: charlie@company.com

logging:
  format: json           # Structured logging for log aggregation
```

### 3. Set Secrets via Environment

**Never put secrets in config files committed to source control.**

```bash
# /etc/sre-toolkit/env (restrict permissions: chmod 600)
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/T.../B.../...
GRAFANA_TOKEN=glsa_xxxxxxxxxxxxxxxxxxxx
PAGERDUTY_ROUTING_KEY=R0xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
PAGERDUTY_API_TOKEN=u+xxxxxxxxxxxxxxxx
PROMETHEUS_TOKEN=eyJhbGciOi...
AWS_PROFILE=production
```

```bash
source /etc/sre-toolkit/env
```

### 4. Verify All Integrations

```bash
sre-toolkit integrations check
```

Expected output:
```
Integration Health Check
┌──────────────┬────────┬──────────────────────────────────┐
│ Service      │ Status │ Details                          │
├──────────────┼────────┼──────────────────────────────────┤
│ Prometheus   │ ✅ OK  │ http://prometheus:9090            │
│ Grafana      │ ✅ OK  │ http://grafana:3000               │
│ Slack        │ ✅ OK  │ Webhook configured                │
│ PagerDuty   │ ✅ OK  │ Routing key: R0xx...xxxx          │
└──────────────┴────────┴──────────────────────────────────┘
```

## Define SLOs

### Create SLO Definitions

Create `slos/api.yaml`:

```yaml
slos:
  - name: api-availability
    service: api-gateway
    sli:
      type: availability
      good_query: 'sum(rate(http_requests_total{code=~"2.."}[5m]))'
      total_query: 'sum(rate(http_requests_total[5m]))'
    target: 99.9
    window: 30d

  - name: api-latency-p99
    service: api-gateway
    sli:
      type: latency
      good_query: 'sum(rate(http_request_duration_seconds_bucket{le="0.5"}[5m]))'
      total_query: 'sum(rate(http_request_duration_seconds_count[5m]))'
    target: 99.0
    window: 30d
```

Create `slos/payments.yaml`:

```yaml
slos:
  - name: payments-availability
    service: payments-service
    sli:
      type: availability
      good_query: 'sum(rate(payment_requests_total{status="success"}[5m]))'
      total_query: 'sum(rate(payment_requests_total[5m]))'
    target: 99.99
    window: 30d
```

### Validate and List

```bash
sre-toolkit slo validate
sre-toolkit slo list
```

### Generate Prometheus Alert Rules

Auto-generate multi-window burn rate alert rules from your SLO definitions:

```bash
sre-toolkit slo generate-rules --output /etc/prometheus/rules/slo-alerts.yaml
```

This creates Prometheus recording/alerting rules that fire when burn rate exceeds safe thresholds. Load them into Prometheus by adding the rules file to your Prometheus config.

## Create Runbooks

### Example: Scale Deployment

Create `runbooks/scale-deployment.yaml`:

```yaml
name: scale-deployment
description: Scale a Kubernetes deployment
params:
  - name: deployment
    description: Deployment name
    required: true
  - name: namespace
    description: Kubernetes namespace
    default: production
  - name: replicas
    description: Target replica count
    required: true
steps:
  - name: Check current state
    type: shell
    command: "kubectl get deployment {{.deployment}} -n {{.namespace}} -o wide"
    timeout: 30s
  - name: Scale deployment
    type: shell
    command: "kubectl scale deployment {{.deployment}} -n {{.namespace}} --replicas={{.replicas}}"
    timeout: 60s
  - name: Wait for rollout
    type: shell
    command: "kubectl rollout status deployment/{{.deployment}} -n {{.namespace}} --timeout=300s"
    timeout: 360s
  - name: Verify
    type: shell
    command: "kubectl get pods -n {{.namespace}} -l app={{.deployment}}"
    timeout: 30s
```

### Execute with Sandbox

```bash
# Dry-run first
sre-toolkit runbook run scale-deployment --dry-run \
  --param deployment=api-gateway --param namespace=production --param replicas=5

# Execute in Docker sandbox (network-isolated, read-only fs, 256MB RAM, 0.5 CPU)
sre-toolkit runbook run scale-deployment --sandbox \
  --param deployment=api-gateway --param namespace=production --param replicas=5

# Or without sandbox for steps needing network access
sre-toolkit runbook run scale-deployment --allow-shell \
  --param deployment=api-gateway --param namespace=production --param replicas=5
```

## Daily Workflows

### Morning Routine

```bash
# Check SLO compliance
sre-toolkit slo calculate --source prometheus

# Review error budgets
sre-toolkit budget status

# Check for active incidents
sre-toolkit incident list --status active

# View who's on-call
sre-toolkit oncall

# Review toil from the past week
sre-toolkit toil report --period weekly
```

### Incident Response

```bash
# 1. Create incident — auto-notifies Slack + creates Grafana annotation
sre-toolkit incident create --title "payment-service 5xx spike" --severity P1

# 2. Escalate to PagerDuty — pages on-call
sre-toolkit incident escalate INC-042

# 3. Add timeline notes during investigation
sre-toolkit incident update INC-042 --note "Identified: Redis connection timeout"

# 4. Run a remediation runbook
sre-toolkit runbook run restart-service --sandbox --param deployment=payment-service

# 5. Resolve — auto-resolves PagerDuty, Grafana annotation, Slack notification
sre-toolkit incident resolve INC-042 --summary "Root cause: Redis maxmemory reached. Increased to 2GB."

# 6. Generate postmortem document
sre-toolkit incident postmortem INC-042 > postmortem-INC-042.md
```

### Log Toil

```bash
# Track manual work for automation justification
sre-toolkit toil log --category deployment --description "Manual config rollout to 3 clusters" --duration 45m
sre-toolkit toil log --category maintenance  --description "Certificate renewal for *.api.com" --duration 20m

# Weekly report with Slack notification if toil exceeds threshold
sre-toolkit toil report --period weekly --notify --threshold 8h
```

## Automated Monitoring (Cron Jobs)

Set up recurring checks to run automatically.

### systemd Timer (Linux)

Create `/etc/systemd/system/sre-toolkit-checks.service`:

```ini
[Unit]
Description=SRE Toolkit automated checks

[Service]
Type=oneshot
EnvironmentFile=/etc/sre-toolkit/env
WorkingDirectory=/opt/sre-toolkit
ExecStart=/bin/bash -c '\
  /usr/local/bin/sre-toolkit budget alert --threshold 20 && \
  /usr/local/bin/sre-toolkit cloud quotas --all-regions --notify && \
  /usr/local/bin/sre-toolkit toil report --period weekly --notify --threshold 8h'
User=sre-toolkit
Group=sre-toolkit
```

Create `/etc/systemd/system/sre-toolkit-checks.timer`:

```ini
[Unit]
Description=Run SRE Toolkit checks every hour

[Timer]
OnCalendar=hourly
Persistent=true

[Install]
WantedBy=timers.target
```

```bash
sudo systemctl enable --now sre-toolkit-checks.timer
```

### Cron (Alternative)

```cron
# Check error budgets every hour — Slack alert if < 20%
0 * * * * source /etc/sre-toolkit/env && cd /opt/sre-toolkit && sre-toolkit budget alert --threshold 20

# Check AWS quotas every 6 hours — Slack alert if usage > 80%
0 */6 * * * source /etc/sre-toolkit/env && cd /opt/sre-toolkit && sre-toolkit cloud quotas --all-regions --notify

# Weekly toil report on Monday 9am — Slack alert if > 8h
0 9 * * 1 source /etc/sre-toolkit/env && cd /opt/sre-toolkit && sre-toolkit toil report --period weekly --notify --threshold 8h

# Generate SLO compliance snapshot daily at midnight
0 0 * * * source /etc/sre-toolkit/env && cd /opt/sre-toolkit && sre-toolkit slo calculate --source prometheus -o json >> /var/log/sre-toolkit/slo-daily.jsonl
```

## Kubernetes Deployment

Deploy the SRE Toolkit as a CronJob in your cluster.

### ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: sre-toolkit-config
  namespace: monitoring
data:
  .sre-toolkit.yaml: |
    slo:
      definitions_dir: /config/slos
    runbook:
      directory: /config/runbooks
      sandbox: false
    prometheus:
      url: http://prometheus-server.monitoring.svc:9090
    grafana:
      url: http://grafana.monitoring.svc:3000
      token: ${GRAFANA_TOKEN}
    slack:
      webhook_url: ${SLACK_WEBHOOK_URL}
    pagerduty:
      routing_key: ${PAGERDUTY_ROUTING_KEY}
    cloud:
      aws:
        region: us-east-1
    logging:
      format: json
```

### Secret

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: sre-toolkit-secrets
  namespace: monitoring
type: Opaque
stringData:
  SLACK_WEBHOOK_URL: "https://hooks.slack.com/services/T.../B.../..."
  GRAFANA_TOKEN: "glsa_..."
  PAGERDUTY_ROUTING_KEY: "R0..."
```

### CronJob — Budget Alerts (Hourly)

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: sre-budget-alert
  namespace: monitoring
spec:
  schedule: "0 * * * *"
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: OnFailure
          containers:
            - name: sre-toolkit
              image: ghcr.io/devopssrepractice/sre-toolkit:latest
              command: ["sre-toolkit", "budget", "alert", "--threshold", "20"]
              envFrom:
                - secretRef:
                    name: sre-toolkit-secrets
              volumeMounts:
                - name: config
                  mountPath: /app/.sre-toolkit.yaml
                  subPath: .sre-toolkit.yaml
                - name: slo-definitions
                  mountPath: /config/slos
                - name: data
                  mountPath: /var/lib/sre-toolkit/data
          volumes:
            - name: config
              configMap:
                name: sre-toolkit-config
            - name: slo-definitions
              configMap:
                name: sre-toolkit-slos
            - name: data
              persistentVolumeClaim:
                claimName: sre-toolkit-data
```

### CronJob — AWS Quota Check (Every 6 Hours)

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: sre-quota-check
  namespace: monitoring
spec:
  schedule: "0 */6 * * *"
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: OnFailure
          serviceAccountName: sre-toolkit  # IAM role via IRSA
          containers:
            - name: sre-toolkit
              image: ghcr.io/devopssrepractice/sre-toolkit:latest
              command: ["sre-toolkit", "cloud", "quotas", "--all-regions", "--notify"]
              envFrom:
                - secretRef:
                    name: sre-toolkit-secrets
              volumeMounts:
                - name: config
                  mountPath: /app/.sre-toolkit.yaml
                  subPath: .sre-toolkit.yaml
          volumes:
            - name: config
              configMap:
                name: sre-toolkit-config
```

### PersistentVolumeClaim for Data

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: sre-toolkit-data
  namespace: monitoring
spec:
  accessModes: [ReadWriteOnce]
  resources:
    requests:
      storage: 1Gi
```

## GitHub Actions CI Integration

Run SRE Toolkit checks as part of your CI/CD pipeline.

### SLO Validation on PR

```yaml
name: SLO Validation
on: [pull_request]
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      - run: go install github.com/devopssrepractice/sre-toolkit@latest
      - run: sre-toolkit slo validate
      - run: sre-toolkit runbook validate
```

### Post-Deploy Budget Check

```yaml
name: Post-Deploy Check
on:
  workflow_run:
    workflows: ["Deploy"]
    types: [completed]
jobs:
  check:
    runs-on: ubuntu-latest
    if: ${{ github.event.workflow_run.conclusion == 'success' }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      - run: go install github.com/devopssrepractice/sre-toolkit@latest
      - name: Check error budgets
        env:
          SRE_TOOLKIT_PROMETHEUS_URL: ${{ secrets.PROMETHEUS_URL }}
          SRE_TOOLKIT_SLACK_WEBHOOK_URL: ${{ secrets.SLACK_WEBHOOK_URL }}
        run: sre-toolkit budget alert --threshold 20
```

## Security Best Practices

1. **Secrets**: Use environment variables or a secrets manager (Vault, AWS Secrets Manager). Never commit tokens to git.
2. **Runbook sandbox**: Always use `--sandbox` in production to isolate runbook shell execution in Docker containers with:
   - `--network none` (no network access)
   - `--read-only` (read-only filesystem)
   - `--memory 256m` (memory limit)
   - `--cpus 0.5` (CPU limit)
3. **Least privilege**: AWS IAM roles should only include the permissions listed in the [Troubleshooting guide](../troubleshooting.md).
4. **Audit logging**: All critical operations (incident create/resolve, runbook execute, escalation) are logged to `~/.sre-toolkit/data/audit.log` with structured JSON entries.
5. **Structured logging**: Use `--log-format json` in production for log aggregation (ELK, Loki, Datadog).
6. **RBAC**: PagerDuty API tokens should use the minimum required permissions (read-only for on-call, service-scoped for events).

## Monitoring the Toolkit Itself

Use the built-in metrics exporter to monitor the toolkit's own usage:

```bash
sre-toolkit metrics
```

Output:
```
SRE Toolkit Self-Observability Metrics
┌───────────────────────────┬────────┐
│ Metric                    │ Value  │
├───────────────────────────┼────────┤
│ Total Incidents           │ 42     │
│ Active Incidents          │ 2      │
│ Total Toil Entries        │ 156    │
│ Toil (last 7 days)       │ 12h30m │
│ Runbook Executions        │ 89     │
│ SLO Definitions           │ 8      │
└───────────────────────────┴────────┘
```

Pipe to JSON for ingestion into your monitoring stack:

```bash
sre-toolkit metrics -o json | curl -X POST http://pushgateway:9091/metrics/job/sre-toolkit -d @-
```

## Architecture Summary

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        Production Environment                          │
│                                                                        │
│  ┌──────────────┐    ┌─────────────┐    ┌──────────────────────────┐  │
│  │  Prometheus   │◄───│ SRE Toolkit │───►│  Grafana                  │  │
│  │  (SLI data)   │    │  (CLI/Cron) │    │  (Annotations)           │  │
│  └──────────────┘    └──────┬──────┘    └──────────────────────────┘  │
│                             │                                          │
│              ┌──────────────┼──────────────┐                          │
│              ▼              ▼              ▼                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐               │
│  │    Slack      │  │  PagerDuty   │  │     AWS      │               │
│  │ (Alerts)      │  │ (Escalation) │  │  (Quotas)    │               │
│  └──────────────┘  └──────────────┘  └──────────────┘               │
│                                                                        │
│  ┌──────────────────────────────────────────────────────────────────┐  │
│  │  Local Storage: ~/.sre-toolkit/data/                             │  │
│  │  incidents/*.json | toil/*.json | audit.log                      │  │
│  └──────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────┘
```

## Checklist

Use this checklist when deploying to a new environment:

- [ ] Binary installed and `sre-toolkit version` works
- [ ] `.sre-toolkit.yaml` created with correct paths
- [ ] SLO definitions in `slos/` directory, validated with `sre-toolkit slo validate`
- [ ] Runbooks in `runbooks/` directory, validated with `sre-toolkit runbook validate`
- [ ] Prometheus URL configured and reachable
- [ ] Grafana token set with Editor role
- [ ] Slack webhook URL configured and tested
- [ ] PagerDuty routing key configured (if using escalation)
- [ ] PagerDuty API token configured (if using on-call viewer)
- [ ] AWS credentials configured (if using cloud quotas)
- [ ] `sre-toolkit integrations check` passes
- [ ] Cron jobs / systemd timers set up for automated monitoring
- [ ] Docker available (if using `--sandbox` for runbooks)
- [ ] Secrets stored securely (env vars, not in config files)
- [ ] `--log-format json` enabled for log aggregation
- [ ] Storage directory writable: `/var/lib/sre-toolkit/data/` or `~/.sre-toolkit/data/`
