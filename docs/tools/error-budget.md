# Error Budget Reporter

The Error Budget Reporter tracks how much of your error budget has been consumed and alerts when thresholds are breached.

## Concepts

The **error budget** is the maximum allowed unreliability within an SLO window:

```
Error Budget = (1 - SLO Target) × Window Duration
```

For a 99.9% SLO over 30 days: `0.1% × 43,200 minutes = 43.2 minutes`

**Budget consumption** is the percentage of the error budget that has been used:

- **0%** — No errors, full budget remaining
- **50%** — Half the budget consumed, on track
- **100%** — Budget exhausted, SLO breached

**Trend indicators** show the direction of budget consumption:

- `↑ improving` — Error rate is decreasing
- `→ stable` — Error rate is steady
- `↓ declining` — Error rate is increasing (budget being consumed faster)

## Commands

### Budget Status

```bash
sre-toolkit budget status
sre-toolkit budget status --service api-gateway
```

Shows a dashboard with:

- Budget total (in minutes)
- Budget consumed (% and absolute)
- Budget remaining (% and absolute)
- Trend indicator

### Budget Report

```bash
# Markdown report
sre-toolkit budget report --format md

# JSON for programmatic consumption
sre-toolkit budget report --format json
```

Generates a detailed report for all SLOs. The markdown format is ideal for pasting into Slack, Confluence, or wiki pages.

### Budget Alert

```bash
sre-toolkit budget alert --threshold 80
sre-toolkit budget alert --threshold 50
```

Checks all SLOs against a consumption threshold:

- **OK** — Budget consumption below threshold
- **ALERT** — Budget consumption exceeds threshold

When Slack is configured, alerts are automatically sent to your webhook channel.

## Alert Thresholds

Recommended alert thresholds for a 30-day window:

| Threshold | When to Use | Action |
|-----------|-------------|--------|
| 50% | Early warning at mid-window | Review recent changes |
| 75% | Significant consumption | Investigate root cause |
| 90% | Near exhaustion | Freeze non-critical changes |
| 100% | Budget exhausted | SLO breach — incident response |

## Integrating with Slack

Configure your `.sre-toolkit.yaml`:

```yaml
slack:
  webhook_url: ${SLACK_WEBHOOK_URL}
```

Then run alerts:

```bash
sre-toolkit budget alert --threshold 80
```

Budget breaches will be sent to your Slack channel with:

- Service and SLO name
- Current consumption percentage
- Budget remaining
- Direct link context
