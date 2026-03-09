# Grafana Integration

The SRE Toolkit posts annotations to Grafana dashboards to mark SLO breaches, incidents, and budget alerts.

## How It Works

```
sre-toolkit  →  POST /api/annotations  →  Grafana Server
             ←  201 Created with annotation ID
```

Annotations appear as vertical lines on Grafana dashboard panels, giving visual context for incidents and SLO events.

## Configuration

### Config File

```yaml
integrations:
  grafana:
    url: "http://grafana.monitoring.svc:3000"
    token: ""  # Service account token
    # Optional: Organization ID (for multi-org setups)
    org_id: 1
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SRE_TOOLKIT_GRAFANA_URL` | Grafana server URL |
| `SRE_TOOLKIT_GRAFANA_TOKEN` | Service account token |
| `SRE_TOOLKIT_GRAFANA_ORG_ID` | Organization ID (default: 1) |

## Setting Up a Service Account Token

Grafana API keys are **deprecated**. Use service account tokens instead:

1. Go to **Grafana → Administration → Users and access → Service accounts**
2. Click **Add service account** (e.g., `sre-toolkit`)
3. Assign the **Editor** role
4. Click **Create**, then go to the **Tokens** tab
5. Click **Add service account token**, generate it, and copy immediately
6. Set the token:

```bash
export SRE_TOOLKIT_GRAFANA_TOKEN="glsa_xxxxxxxxxxxx"
```

> **Note:** Legacy `api_key` config is still supported for backward compatibility but will be removed in a future release.

## When Annotations Are Created

The toolkit creates annotations automatically when:

| Event | Tag | Color |
|-------|-----|-------|
| SLO breach detected | `slo-breach` | Red |
| Error budget exhausted | `budget-exhausted` | Orange |
| Incident created | `incident-created` | Red |
| Incident resolved | `incident-resolved` | Green |
| Budget alert threshold crossed | `budget-alert` | Yellow |

## Usage

### Automatic Annotations

When Grafana is configured, annotations are posted automatically during operations:

```bash
# This creates an annotation if compliance < target
sre-toolkit slo calculate --config slo.yaml --source prometheus

# This creates an annotation when the incident is created
sre-toolkit incident create --title "Database failover" --severity critical

# This creates an annotation when resolved
sre-toolkit incident resolve --id INC-001 --summary "Failover completed"
```

### Annotation Format

Each annotation includes:

```json
{
  "dashboardUID": "",
  "time": 1700000000000,
  "timeEnd": 0,
  "tags": ["sre-toolkit", "incident-created", "critical"],
  "text": "<b>Incident INC-001</b><br>Database failover<br>Severity: critical"
}
```

## Dashboard Setup

### Showing Annotations on Panels

1. Open your Grafana dashboard
2. Click **Dashboard Settings → Annotations**
3. Add a new annotation query:
   - **Name**: SRE Toolkit Events
   - **Data source**: -- Grafana --
   - **Filter by tag**: `sre-toolkit`
4. Save and apply

### Filtering by Event Type

Use specific tags to show only certain events:

- `slo-breach` — SLO violations only
- `incident-created` + `incident-resolved` — Incident lifecycle
- `budget-alert` — Budget threshold warnings

### Example Dashboard JSON

```json
{
  "annotations": {
    "list": [
      {
        "datasource": "-- Grafana --",
        "enable": true,
        "iconColor": "rgba(255, 96, 96, 1)",
        "name": "SRE Toolkit Events",
        "tags": ["sre-toolkit"],
        "type": "tags"
      }
    ]
  }
}
```

## Troubleshooting

| Issue | Cause | Fix |
|-------|-------|-----|
| `401 Unauthorized` | Invalid API key | Regenerate service account token |
| `403 Forbidden` | Key lacks Editor role | Update service account role to Editor |
| `404 Not Found` | Wrong URL or `/api/annotations` not available | Check Grafana URL; ensure API is enabled |
| Annotations not visible | Not enabled on dashboard | Add annotation filter in dashboard settings |
| Wrong organization | Multi-org Grafana | Set `SRE_TOOLKIT_GRAFANA_ORG_ID` |

## Further Reading

- [Grafana Annotations API](https://grafana.com/docs/grafana/latest/developers/http_api/annotations/)
- [Grafana Service Accounts](https://grafana.com/docs/grafana/latest/administration/service-accounts/)
- [Error Budget Reporter](../tools/error-budget.md)
