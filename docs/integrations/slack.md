# Slack Integration

The SRE Toolkit sends notifications to Slack channels for incidents, budget alerts, and SLO breaches.

## How It Works

```
sre-toolkit  →  POST webhook URL  →  Slack Incoming Webhook
             ←  200 OK
```

Messages are sent as Slack Block Kit payloads with rich formatting, color-coded by severity.

## Configuration

### Config File

```yaml
integrations:
  slack:
    webhook_url: ""
    # Optional: Override default channel
    channel: "#sre-alerts"
    # Optional: Custom bot name
    username: "SRE Toolkit"
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SRE_TOOLKIT_SLACK_WEBHOOK_URL` | Slack Incoming Webhook URL |
| `SRE_TOOLKIT_SLACK_CHANNEL` | Override channel (optional) |

## Setting Up the Webhook

### Option 1: Incoming Webhook App

1. Go to [Slack App Directory](https://api.slack.com/apps)
2. Create a new app → **From scratch**
3. Go to **Incoming Webhooks** → Enable
4. Click **Add New Webhook to Workspace**
5. Select the channel (e.g., `#sre-alerts`)
6. Copy the webhook URL

```bash
export SRE_TOOLKIT_SLACK_WEBHOOK_URL="https://hooks.slack.com/services/T00/B00/xxxx"
```

### Option 2: Slack App with Bot Token

For more advanced setups, create a Slack App with `chat:write` scope and use the bot token. The toolkit's webhook integration accepts standard Slack webhook URLs.

## When Notifications Are Sent

| Event | Channel | Color |
|-------|---------|-------|
| Incident created (critical/high) | `#sre-alerts` | Red |
| Incident resolved | `#sre-alerts` | Green |
| Error budget < 20% | `#sre-alerts` | Orange |
| Error budget exhausted (0%) | `#sre-alerts` | Red |
| SLO breach detected | `#sre-alerts` | Red |

## Usage

### Automatic Notifications

When Slack is configured, notifications are sent automatically:

```bash
# Sends Slack alert if budget < threshold
sre-toolkit budget alert --config slo.yaml --threshold 20

# Sends Slack notification for critical/high incidents
sre-toolkit incident create --title "Database failover" --severity critical

# Sends Slack notification when resolved
sre-toolkit incident resolve --id INC-001 --summary "Failover completed"
```

## Message Format

### Incident Created

```
🚨 Incident Created: INC-001
━━━━━━━━━━━━━━━━━━━━━━━━━━
Title:    Database failover
Severity: critical
Status:   open
Created:  2024-01-15 10:30:00 UTC
```

### Budget Alert

```
⚠️ Error Budget Alert
━━━━━━━━━━━━━━━━━━━━━
Service:   api-gateway
SLO:       API Availability (99.9%)
Remaining: 12.5%
Window:    30d
Action:    Freeze deployments and investigate
```

### Incident Resolved

```
✅ Incident Resolved: INC-001
━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Title:    Database failover
Duration: 45m
Summary:  Failover completed, all replicas healthy
```

## Channel Routing

You can route different event types to different channels by configuring per-tool settings:

```yaml
integrations:
  slack:
    webhook_url: "https://hooks.slack.com/services/T00/B00/default"
    channel: "#sre-alerts"
```

For multiple channels, set up multiple Slack webhooks in your Slack workspace, each pointed at a different channel. The toolkit sends to the channel associated with the webhook URL.

## Best Practices

### Reduce Noise

- Set reasonable budget alert thresholds (e.g., 20%, 10%, 5%) instead of alerting at every percentage
- Only auto-notify for critical/high severity incidents
- Use Slack's mute/notification settings for non-urgent channels

### Pair with PagerDuty

Slack notifications are informational. For paging on-call engineers, pair with a dedicated incident management tool (PagerDuty, Opsgenie). The toolkit's Slack integration is for visibility, not paging.

### Security

- **Never commit webhook URLs** to version control
- Use environment variables or secrets management (Vault, AWS Secrets Manager)
- Rotate webhook URLs periodically
- Restrict webhook scope to specific channels

## Troubleshooting

| Issue | Cause | Fix |
|-------|-------|-----|
| `invalid_payload` | Malformed JSON | Check for special characters in incident title |
| `channel_not_found` | Webhook channel deleted | Recreate the webhook for a valid channel |
| `403 Forbidden` | Webhook revoked or app uninstalled | Create a new webhook URL |
| No messages received | Webhook URL not configured | Set `SRE_TOOLKIT_SLACK_WEBHOOK_URL` |
| Messages go to wrong channel | Channel override mismatch | Check `channel` config or create a new webhook |

## Further Reading

- [Slack Incoming Webhooks](https://api.slack.com/messaging/webhooks)
- [Slack Block Kit](https://api.slack.com/block-kit)
- [Incident Commander Guide](../tools/incident-commander.md)
- [Error Budget Reporter](../tools/error-budget.md)
