# Incident Commander

The Incident Commander provides a structured incident lifecycle with timeline tracking and postmortem generation.

## Incident Lifecycle

```
open → investigating → mitigated → resolved
```

| Status | Description |
|--------|-------------|
| `open` | Incident created, not yet being worked |
| `investigating` | Team is actively investigating the issue |
| `mitigated` | Impact is reduced, root cause may not be found yet |
| `resolved` | Incident is fully resolved, root cause identified |

## Commands

### Create an Incident

```bash
sre-toolkit incident create --title "API Gateway 5xx spike" --severity P1 --commander "oncall@sre.com"
sre-toolkit incident create --title "Database connection timeout" --severity P2
```

**Flags:**

| Flag | Required | Default | Description |
|------|----------|---------|-------------|
| `--title` | Yes | — | Incident title |
| `--severity` | No | P3 | Severity: P1, P2, P3, P4 |
| `--commander` | No | — | Incident commander name or email |
| `--description` | No | — | Detailed incident description |

**Severity Levels:**

| Level | Description | Response Time | Example |
|-------|-------------|---------------|---------|
| P1 | Critical | Immediate | Service down, data loss |
| P2 | High | < 30 min | Major feature broken, high error rate |
| P3 | Medium | < 4 hours | Degraded performance, minor feature broken |
| P4 | Low | Next business day | Cosmetic issues, minor bugs |

### Update an Incident

```bash
sre-toolkit incident update inc-abc123 --status investigating --note "Checking API gateway logs"
sre-toolkit incident update inc-abc123 --status mitigated --note "Root cause found, rolling back deploy"
```

Each update creates a timestamped entry in the incident timeline.

### Resolve an Incident

```bash
sre-toolkit incident resolve inc-abc123 --note "Rolled back to v2.3.0, error rates normalized"
```

### List Incidents

```bash
sre-toolkit incident list
sre-toolkit incident list --status open
sre-toolkit incident list -o json
```

### View Timeline

```bash
sre-toolkit incident timeline inc-abc123
```

Shows a chronological timeline of all status changes, notes, and actions with timestamps.

### Generate Postmortem

```bash
sre-toolkit incident postmortem inc-abc123
```

Generates a markdown postmortem template rendered with [Glamour](https://github.com/charmbracelet/glamour), including:

- Incident summary and metadata
- Full timeline table
- Action items checklist
- Lessons learned section

The template includes `[TODO]` placeholders for the parts that require human input (root cause analysis, impact assessment, action items).

### Interactive Incident Viewer

```bash
sre-toolkit incident view
```

Launches a full-screen interactive TUI for browsing incidents:

- **Arrow keys / j/k** — Navigate between incidents
- **Enter** — View incident detail with timeline
- **q / Esc** — Exit

## Data Storage

Incidents are stored as JSON files in `~/.sre-toolkit/data/incidents/`.

Each incident file contains:

- Incident metadata (ID, title, severity, status, commander)
- Timeline array with timestamped events
- Creation and update timestamps

## Slack Integration

When Slack is configured, the following notifications are sent automatically:

| Event | Notification |
|-------|-------------|
| Incident created | Rich message with severity color, title, commander |
| Status updated | Status change with note and emoji indicators |
| Incident resolved | Resolution confirmation with duration |

Configure in `.sre-toolkit.yaml`:

```yaml
slack:
  webhook_url: ${SLACK_WEBHOOK_URL}
```

## Best Practices

1. **Always set severity** — Drives escalation and response expectations
2. **Update frequently** — Each update creates a timeline entry for the postmortem
3. **Include notes** — Detailed notes make the postmortem more useful
4. **Generate postmortems promptly** — While context is fresh
5. **Track action items** — Use the postmortem action items to drive improvements
