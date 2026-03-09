# PagerDuty Integration

The SRE Toolkit integrates with PagerDuty for incident escalation and on-call schedule visibility.

## How It Works

Two PagerDuty APIs are used:

```
┌─────────────────────────────────────────────────────────────────┐
│  Incident Escalation (Events API v2)                            │
│  sre-toolkit  →  POST events.pagerduty.com/v2/enqueue  →  PD   │
│               ←  202 Accepted (dedup_key)                       │
├─────────────────────────────────────────────────────────────────┤
│  On-Call Schedules (REST API)                                   │
│  sre-toolkit  →  GET api.pagerduty.com/oncalls  →  PD          │
│               ←  200 JSON (on-call entries)                     │
└─────────────────────────────────────────────────────────────────┘
```

## Configuration

### Config File

```yaml
pagerduty:
  # Events API v2 routing key (for triggering/resolving incidents)
  routing_key: ${PAGERDUTY_ROUTING_KEY}
  # REST API token (for on-call schedule queries)
  api_token: ${PAGERDUTY_API_TOKEN}
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SRE_TOOLKIT_PAGERDUTY_ROUTING_KEY` | Events API v2 integration/routing key |
| `SRE_TOOLKIT_PAGERDUTY_API_TOKEN` | REST API user or service token |

## Setting Up PagerDuty

### Step 1: Create an Events API v2 Integration

This is used for triggering and resolving incidents.

1. Go to **PagerDuty → Services → Your Service → Integrations**
2. Click **Add Integration**
3. Select **Events API v2**
4. Copy the **Integration Key** (this is your routing key)

```bash
export SRE_TOOLKIT_PAGERDUTY_ROUTING_KEY="R0xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
```

### Step 2: Create a REST API Token (Optional)

This is used for querying on-call schedules.

1. Go to **PagerDuty → My Profile → User Settings → Create API User Token**
   — or for a service-level token: **Integrations → API Access Keys → Create New API Key**
2. Copy the token

```bash
export SRE_TOOLKIT_PAGERDUTY_API_TOKEN="u+xxxxxxxxxxxxxxxx"
```

## Usage

### Escalate an Incident

When a local SRE Toolkit incident needs immediate attention, escalate it to PagerDuty:

```bash
# Escalate using configured routing key
sre-toolkit incident escalate INC-042

# Override routing key for a different PagerDuty service
sre-toolkit incident escalate INC-042 --routing-key R0xxxxx
```

This sends a **trigger** event to PagerDuty with:
- **Summary**: Incident title and severity
- **Source**: `sre-toolkit`
- **Severity**: Maps SRE Toolkit severity to PagerDuty severity (P1 → critical, P2 → error, P3 → warning, P4 → info)
- **Dedup Key**: Incident ID (prevents duplicate alerts)

### Auto-Resolve on Incident Close

When you resolve an incident in SRE Toolkit, PagerDuty is automatically notified:

```bash
sre-toolkit incident resolve INC-042 --summary "Root cause: connection pool exhaustion"
```

If the incident was previously escalated to PagerDuty, a **resolve** event is sent automatically using the same dedup key.

### View On-Call Schedule

Query PagerDuty for current on-call assignments:

```bash
sre-toolkit oncall
```

Output:

```
┌─────────────────────────────────────────────────────────┐
│               On-Call Schedule                          │
├──────────┬────────────┬────────────────────────────────┤
│ Schedule │ User       │ Escalation Policy              │
├──────────┼────────────┼────────────────────────────────┤
│ Primary  │ Alice Wang │ Platform Engineering            │
│ Backup   │ Bob Chen   │ Platform Engineering            │
└──────────┴────────────┴────────────────────────────────┘
```

If the PagerDuty API token is not configured, the command falls back to the local `oncall.schedules` config.

### Incident Lifecycle with PagerDuty

A typical production workflow:

```bash
# 1. Create incident (Slack + Grafana annotation fire automatically)
sre-toolkit incident create --title "API 5xx spike" --severity P1

# 2. Escalate to PagerDuty (pages the on-call engineer)
sre-toolkit incident escalate INC-001

# 3. Check who is on-call
sre-toolkit oncall

# 4. Work the incident, add timeline notes
sre-toolkit incident update INC-001 --note "Identified: connection pool exhaustion in db-pool-01"

# 5. Resolve (auto-resolves PagerDuty, Grafana annotation, Slack notification)
sre-toolkit incident resolve INC-001 --summary "Increased pool size from 50 to 200"

# 6. Generate postmortem
sre-toolkit incident postmortem INC-001
```

## Deduplication

PagerDuty Events API v2 uses **dedup keys** to prevent duplicate alerts. The SRE Toolkit uses the incident ID (e.g., `INC-042`) as the dedup key. This means:

- Multiple escalation attempts for the same incident will not create duplicate PagerDuty alerts
- The resolve event correctly closes the PagerDuty incident using the same dedup key

## Troubleshooting

### Escalation not triggering

1. Verify routing key is set:
   ```bash
   sre-toolkit integrations check
   ```
2. Check the routing key is for an **Events API v2** integration (not API v1)
3. Ensure the PagerDuty service is not in maintenance mode

### On-call shows empty or falls back to local config

1. Verify API token is set:
   ```bash
   echo $SRE_TOOLKIT_PAGERDUTY_API_TOKEN
   ```
2. Check token permissions — needs read access to on-calls
3. Test the API directly:
   ```bash
   curl -H "Authorization: Token token=$SRE_TOOLKIT_PAGERDUTY_API_TOKEN" \
     "https://api.pagerduty.com/oncalls?earliest=true"
   ```

### Integration health check shows PagerDuty as "not configured"

Ensure at least one of these is set:
```bash
export SRE_TOOLKIT_PAGERDUTY_ROUTING_KEY="R0..."   # For escalation
export SRE_TOOLKIT_PAGERDUTY_API_TOKEN="u+..."      # For on-call queries
```
