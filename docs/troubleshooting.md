# Troubleshooting

Common issues and solutions for the SRE Toolkit.

## Installation

### `go install` fails with version error

```
go: github.com/devopssrepractice/sre-toolkit@latest: module not found
```

**Fix:** The module may not be published yet. Clone and build from source:

```bash
git clone https://github.com/devopssrepractice/sre-toolkit.git
cd sre-toolkit
make build
```

### Binary not found after `go install`

```
sre-toolkit: command not found
```

**Fix:** Ensure `$GOPATH/bin` (or `$GOBIN`) is in your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Configuration

### Config file not found

```
Error: config file not found
```

**Fix:** Run `sre-toolkit init` to create the default config, or specify the path:

```bash
sre-toolkit init
# or
sre-toolkit --config /path/to/sre-toolkit.yaml slo list
```

### Environment variables not being read

**Fix:** Ensure the prefix is correct. All env vars use `SRE_TOOLKIT_` prefix:

```bash
# Correct
export SRE_TOOLKIT_PROMETHEUS_URL="http://localhost:9090"

# Wrong — no prefix
export PROMETHEUS_URL="http://localhost:9090"
```

## SLO Calculator

### `slo calculate` returns 0% compliance

**Possible causes:**
1. SLO config has wrong metric names
2. Prometheus is not returning data for the specified window
3. Metric label filters don't match any series

**Debug steps:**
```bash
# Validate your SLO config first
sre-toolkit slo validate --config slo.yaml

# Check if Prometheus has the metric
curl 'http://prometheus:9090/api/v1/query?query=http_requests_total'

# Try with verbose output
sre-toolkit slo calculate --config slo.yaml --source prometheus --verbose
```

### `slo validate` reports errors

```
Error: SLO "API Availability" has invalid target: must be between 0 and 100
```

**Fix:** SLO targets are percentages (e.g., `99.9`, not `0.999`):

```yaml
slos:
  - name: "API Availability"
    target: 99.9    # Correct: percentage
    # target: 0.999 # Wrong: decimal
```

## Error Budget

### Budget shows negative remaining

This is expected when the SLO has been breached. The negative value represents how much over-budget you are:

```
Budget Remaining: -5.2%
```

**Action:** Focus on reliability improvements until the budget recovers in the next window.

### Budget calculations seem wrong

**Check:**
1. Window period matches your intent (e.g., `30d` vs `7d`)
2. Prometheus time range covers the full window
3. No metric resets occurred (counter resets can skew rates)

## Runbook Engine

### `runbook run` hangs on a step

**Possible causes:**
1. A shell command is waiting for input
2. Command is long-running without a timeout

**Fix:** Add timeouts to runbook steps:

```yaml
steps:
  - name: "Check disk space"
    type: shell
    command: "df -h"
    timeout: "30s"
```

Press `Ctrl+C` to abort the current execution.

### Permission denied on shell commands

```
Error: step "Restart service" failed: permission denied
```

**Fix:** The toolkit runs commands as the current user. If a step requires elevated permissions, use `sudo` in the command or run the toolkit with appropriate permissions.

> **Security Warning:** Never run the toolkit as root unless absolutely necessary.

## Incident Commander

### Incident ID conflicts

```
Error: incident INC-042 already exists
```

**Fix:** Incident IDs are auto-generated sequentially. This error means the data directory has a conflict. Check `~/.sre-toolkit/data/incidents/` for duplicate files.

### Postmortem template looks wrong

**Fix:** Postmortem output uses Markdown. Pipe it to a file or viewer:

```bash
sre-toolkit incident postmortem --id INC-001 > postmortem.md
```

## Toil Tracker

### `toil report` shows no data

**Fix:** Ensure you've logged toil entries first:

```bash
# Log some toil entries
sre-toolkit toil log --task "Manual deploy" --duration 30m --category deployment
sre-toolkit toil log --task "Cert renewal" --duration 15m --category maintenance

# Now generate the report
sre-toolkit toil report
```

## Integrations

### Prometheus connection refused

```
Error: connection refused: http://localhost:9090
```

**Fix:**
1. Verify Prometheus is running: `curl http://localhost:9090/-/healthy`
2. Check the URL in config: `sre-toolkit config show`
3. If using Kubernetes, ensure port forwarding: `kubectl port-forward svc/prometheus 9090:9090`

### Slack notifications not arriving

**Debug steps:**
1. Test the webhook directly:
   ```bash
   curl -X POST -H 'Content-type: application/json' \
     --data '{"text":"Test from SRE Toolkit"}' \
     "$SRE_TOOLKIT_SLACK_WEBHOOK_URL"
   ```
2. Check webhook URL is set: `echo $SRE_TOOLKIT_SLACK_WEBHOOK_URL`
3. Verify the Slack app is still installed in the workspace
4. Check if the channel still exists

### Grafana annotations not appearing

**Debug steps:**
1. Check service account token permissions (needs Editor role)
2. Verify URL: `curl -H "Authorization: Bearer $SRE_TOOLKIT_GRAFANA_TOKEN" http://grafana:3000/api/org`
3. Ensure annotation queries are enabled on the dashboard (Dashboard Settings → Annotations → filter by tag `sre-toolkit`)

### PagerDuty escalation not triggering

**Debug steps:**
1. Verify routing key is configured:
   ```bash
   sre-toolkit integrations check
   ```
2. Ensure the routing key is for an **Events API v2** integration (not v1)
3. Check if the PagerDuty service is in maintenance mode
4. Test directly:
   ```bash
   curl -X POST https://events.pagerduty.com/v2/enqueue \
     -H 'Content-Type: application/json' \
     -d '{"routing_key":"YOUR_KEY","event_action":"trigger","payload":{"summary":"test","source":"sre-toolkit","severity":"info"}}'
   ```

### PagerDuty on-call returns empty / falls back to local config

**Debug steps:**
1. Verify API token: `echo $SRE_TOOLKIT_PAGERDUTY_API_TOKEN`
2. Token needs read access to on-calls
3. Test API:
   ```bash
   curl -H "Authorization: Token token=$SRE_TOOLKIT_PAGERDUTY_API_TOKEN" \
     "https://api.pagerduty.com/oncalls?earliest=true"
   ```

## Runbook Sandbox

### Docker sandbox fails to start

```
Error: failed to start sandbox container
```

**Fix:**
1. Ensure Docker is installed and running: `docker info`
2. The current user must have Docker permissions (member of `docker` group or `sudo`)
3. The Docker socket must be accessible: `ls -la /var/run/docker.sock`

### Sandbox command times out

The sandbox runs with resource limits: 256MB memory, 0.5 CPU, no network access.

**Fix:** Ensure your runbook step can complete within these constraints. For long-running or memory-intensive operations, run without `--sandbox`:

```bash
sre-toolkit runbook run my-runbook --allow-shell  # No sandbox
```

### Sandbox has no network access

This is by design. The `--sandbox` flag runs Docker with `--network none` for security isolation. If your runbook step needs network access, use `--allow-shell` instead (without `--sandbox`).

## On-Call Viewer

### `oncall` shows nothing

**Possible causes:**
1. Neither PagerDuty API token nor local oncall config is set
2. PagerDuty API token lacks permissions

**Fix:**

Option A — PagerDuty:
```bash
export SRE_TOOLKIT_PAGERDUTY_API_TOKEN="u+..."
sre-toolkit oncall
```

Option B — Local config in `.sre-toolkit.yaml`:
```yaml
oncall:
  schedules:
    - name: primary
      members:
        - name: Alice
          email: alice@team.com
```

## Self-Observability Metrics

### `metrics` shows all zeros

The metrics command reads from local storage (`~/.sre-toolkit/data/`). If you haven't created incidents, logged toil, or run SLO calculations, all counters will be zero.

**Fix:** Use the toolkit to generate data:
```bash
sre-toolkit incident create --title "Test" --severity P3
sre-toolkit toil log --category testing --description "Manual QA" --duration 30m
sre-toolkit slo calculate --offline --sli-value 99.95
sre-toolkit metrics
```

## Cloud Quotas (AWS)

### `cloud quotas` returns permission errors

```
Error: operation error Service Quotas: ListServiceQuotas ... AccessDeniedException
```

**Fix:** The IAM user/role needs these permissions:
```json
{
  "Effect": "Allow",
  "Action": [
    "servicequotas:ListServiceQuotas",
    "servicequotas:GetServiceQuota",
    "cloudwatch:GetMetricData",
    "ec2:DescribeInstances",
    "lambda:ListFunctions",
    "rds:DescribeDBInstances",
    "s3:ListBuckets",
    "elasticloadbalancing:DescribeLoadBalancers",
    "autoscaling:DescribeAutoScalingGroups",
    "iam:ListUsers",
    "sts:GetCallerIdentity"
  ],
  "Resource": "*"
}
```

### `--all-regions` is slow

Multi-region quota checks query every AWS region sequentially. This is expected to take 30-60 seconds depending on the number of services configured.

**Tip:** Use `--notify` to get a Slack alert only when quotas exceed 80% usage, and run as a cron job rather than interactively.

## TUI / Display Issues

### Colors not showing

**Possible causes:**
1. Terminal doesn't support 256 colors
2. Running inside a pipe or non-TTY

**Fix:**
```bash
# Check terminal color support
echo $TERM    # Should be xterm-256color or similar
tput colors   # Should be 256

# Force color output
export CLICOLOR_FORCE=1
```

### Interactive dashboards not working

The SLO dashboard and incident viewer require a terminal that supports alternate screen buffers.

**Known incompatible environments:**
- CI/CD pipelines
- `script` command output
- Some IDE terminals

**Fix:** Use a standard terminal emulator (iTerm2, Alacritty, Kitty, GNOME Terminal).

## Getting Help

If your issue isn't listed here:

1. Run with `--verbose` for detailed output
2. Check the [GitHub Issues](https://github.com/devopssrepractice/sre-toolkit/issues)
3. Open a [new issue](https://github.com/devopssrepractice/sre-toolkit/issues/new/choose) with:
   - OS and terminal info
   - SRE Toolkit version (`sre-toolkit version`)
   - Steps to reproduce
   - Expected vs actual behavior
