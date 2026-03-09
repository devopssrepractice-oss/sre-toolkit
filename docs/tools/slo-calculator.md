# SLO Calculator

The SLO Calculator helps you define, validate, and track Service Level Objectives with Prometheus metrics.

## Concepts

An **SLO** (Service Level Objective) consists of:

- **SLI** (Service Level Indicator) — A measurable metric (availability, latency, error rate)
- **Target** — The desired threshold (e.g., 99.9%)
- **Window** — The time period (e.g., 30 days rolling)

The **error budget** is the allowed failure: `100% - target`. A 99.9% SLO has a 0.1% error budget, which equals ~43 minutes of downtime per 30-day window.

The **burn rate** measures how fast you're consuming the error budget. A burn rate of 1.0x means you'll exhaust the budget exactly at the window boundary.

## SLO Definition Format

Create YAML files in your `slos/` directory:

```yaml
slos:
  - name: api-availability
    service: api-gateway
    sli:
      type: availability
      good_query: "sum(rate(http_requests_total{code=~\"2..\"}[5m]))"
      total_query: "sum(rate(http_requests_total[5m]))"
    target: 99.9
    window: 30d

  - name: api-latency-p99
    service: api-gateway
    sli:
      type: latency
      good_query: "sum(rate(http_request_duration_seconds_bucket{le=\"0.5\"}[5m]))"
      total_query: "sum(rate(http_request_duration_seconds_count[5m]))"
    target: 99.0
    window: 30d
```

### Fields

| Field | Required | Description |
|-------|----------|-------------|
| `name` | Yes | Unique SLO identifier |
| `service` | Yes | Service name this SLO belongs to |
| `sli.type` | Yes | SLI type: `availability`, `latency`, `error_rate` |
| `sli.good_query` | Yes | PromQL query returning good events rate |
| `sli.total_query` | Yes | PromQL query returning total events rate |
| `target` | Yes | Target percentage (e.g., 99.9) |
| `window` | Yes | Time window (e.g., `30d`, `7d`) |

## Commands

### List SLOs

```bash
sre-toolkit slo list
sre-toolkit slo list -o json
```

Shows all configured SLOs with service, SLI type, target, and window.

### Calculate SLO Status

```bash
# With Prometheus configured
sre-toolkit slo calculate

# Offline mode (manual SLI value)
sre-toolkit slo calculate --offline --sli-value 99.95

# Filter by service
sre-toolkit slo calculate --offline --sli-value 99.95 --service api-gateway
```

Output shows: current value, target, budget remaining %, burn rate, and health status.

### Burn Rate Analysis

```bash
sre-toolkit slo burn-rate --service api-gateway
sre-toolkit slo burn-rate --service api-gateway -o json
```

Calculates multi-window burn rates (1h, 6h, 1d, 3d, 30d) with severity classification:

| Burn Rate | Severity | Meaning |
|-----------|----------|---------|
| < 1.0x | NORMAL | Budget consumption is sustainable |
| 1.0x – 2.0x | WARNING | Budget will exhaust before window ends |
| 2.0x – 10.0x | HIGH | Rapid budget consumption |
| > 10.0x | CRITICAL | Emergency — budget exhausting fast |

### Validate Definitions

```bash
sre-toolkit slo validate
sre-toolkit slo validate ./custom-slos/
```

Checks SLO YAML files for:

- Required fields (name, service, SLI queries, target, window)
- Valid target range (0–100)
- Valid SLI types
- PromQL query syntax

### Interactive Dashboard

```bash
sre-toolkit slo dashboard
```

Launches a full-screen interactive TUI dashboard using [Bubbletea](https://github.com/charmbracelet/bubbletea):

- **Arrow keys / j/k** — Navigate between SLOs
- **Enter** — View SLO detail panel
- **q / Esc** — Exit

## PromQL Examples

### Availability SLO

Measures the ratio of successful requests:

```yaml
sli:
  type: availability
  good_query: "sum(rate(http_requests_total{code=~\"2..\"}[5m]))"
  total_query: "sum(rate(http_requests_total[5m]))"
```

### Latency SLO (P99)

Measures the ratio of requests completing within a threshold:

```yaml
sli:
  type: latency
  good_query: "sum(rate(http_request_duration_seconds_bucket{le=\"0.5\"}[5m]))"
  total_query: "sum(rate(http_request_duration_seconds_count[5m]))"
```

### Error Rate SLO

Measures the inverse of error ratio:

```yaml
sli:
  type: error_rate
  good_query: "sum(rate(http_requests_total{code!~\"5..\"}[5m]))"
  total_query: "sum(rate(http_requests_total[5m]))"
```

### Multi-service with Labels

```yaml
sli:
  type: availability
  good_query: "sum(rate(grpc_server_handled_total{grpc_code=\"OK\",grpc_service=\"payment.PaymentService\"}[5m]))"
  total_query: "sum(rate(grpc_server_handled_total{grpc_service=\"payment.PaymentService\"}[5m]))"
```
