# Toil Tracker

The Toil Tracker helps you measure operational toil, identify automation opportunities, and calculate ROI.

## What is Toil?

Google's SRE book defines **toil** as:

> The kind of work tied to running a production service that tends to be manual, repetitive, automatable, tactical, devoid of enduring value, and that scales linearly as a service grows.

Tracking toil is essential because:

- It makes invisible work visible
- It quantifies the cost of manual operations
- It provides data to justify automation investments
- It helps teams set toil reduction targets

## Categories

SRE Toolkit includes 7 built-in toil categories:

| Category | Description |
|----------|-------------|
| `deployment` | Manual deploys, rollbacks, config changes |
| `monitoring` | Alert tuning, dashboard creation, false alarm triage |
| `capacity` | Manual scaling, resource provisioning, quota requests |
| `access-management` | Granting/revoking access, key rotation, cert renewal |
| `incident-response` | Manual mitigation, on-call escalation handling |
| `config-changes` | Firewall rules, DNS changes, feature flags |
| `on-call` | Pages, triage, handoffs, context switching |

```bash
sre-toolkit toil categories
```

## Commands

### Log Toil

```bash
sre-toolkit toil log \
  --category deployment \
  --description "Manual deploy of payment-service v3.2.0" \
  --duration 30m

sre-toolkit toil log \
  --category monitoring \
  --description "Tuning high-cardinality alerts" \
  --duration 2h \
  --automation full \
  --frequency weekly
```

**Flags:**

| Flag | Required | Default | Description |
|------|----------|---------|-------------|
| `--category` | Yes | — | Toil category |
| `--description` | Yes | — | Description of the work |
| `--duration` | Yes | — | Time spent (e.g., `30m`, `1h`, `2h30m`) |
| `--automation` | No | `partial` | Automation potential: `none`, `partial`, `full` |
| `--frequency` | No | `ad-hoc` | How often this occurs: `daily`, `weekly`, `monthly`, `ad-hoc` |

**Automation Levels:**

| Level | Description |
|-------|-------------|
| `none` | Cannot be automated (requires human judgment) |
| `partial` | Partially automatable (some manual steps remain) |
| `full` | Fully automatable (no human intervention needed) |

### Generate Report

```bash
sre-toolkit toil report --period weekly
sre-toolkit toil report --period monthly
```

Reports include:

- Total entries and total time spent
- Breakdown by category with count, total time, and average time
- Estimated annual savings from automation
- Distribution bar chart showing category proportions

### Analyze Automation ROI

```bash
sre-toolkit toil analyze
sre-toolkit toil analyze -o json
```

The analyzer identifies toil entries sorted by automation potential:

- Tasks marked as `full` or `partial` automation are prioritized
- Longer-duration tasks are ranked higher
- Frequency multipliers estimate annual impact:
  - `daily` × 250 (working days)
  - `weekly` × 50
  - `monthly` × 12
  - `ad-hoc` × 4

**Estimated annual savings** = `duration × frequency_multiplier × automation_factor`

Where `automation_factor` is:

- `full`: 0.9 (90% time saved)
- `partial`: 0.5 (50% time saved)
- `none`: 0 (no savings)

## Data Storage

Toil entries are stored as JSON files in `~/.sre-toolkit/data/toil/`.

## Using Toil Data

### Setting Team Goals

A common SRE target is to keep toil below 50% of team time. Use the weekly report to track progress:

```bash
# Weekly check-in
sre-toolkit toil report --period weekly
```

### Justifying Automation Projects

Use the `analyze` command to build a business case:

```bash
sre-toolkit toil analyze
```

The output shows estimated annual savings, which can be used in project proposals.

### Integration with Incidents

When manual work is required during incident response, log it:

```bash
sre-toolkit toil log \
  --category incident-response \
  --description "Manual rollback during inc-abc123" \
  --duration 45m \
  --automation full
```

This creates a data trail linking toil to specific incidents.
