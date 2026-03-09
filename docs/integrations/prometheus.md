# Prometheus Integration

The SRE Toolkit connects to Prometheus to query real-time SLI metrics for SLO calculations.

## How It Works

The toolkit sends PromQL queries to the Prometheus HTTP API (`/api/v1/query`) to retrieve current metric values. These values are used by `slo calculate` when `--source prometheus` is specified.

```
sre-toolkit  →  HTTP GET /api/v1/query  →  Prometheus Server
             ←  JSON response with metric values
```

## Configuration

### Config File

```yaml
integrations:
  prometheus:
    url: "http://prometheus.monitoring.svc:9090"
    # Optional: Basic auth
    username: ""
    password: ""
    # Optional: Bearer token
    token: ""
    # Optional: TLS
    tls_skip_verify: false
    ca_cert: ""
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SRE_TOOLKIT_PROMETHEUS_URL` | Prometheus server URL |
| `SRE_TOOLKIT_PROMETHEUS_TOKEN` | Bearer token for authentication |
| `SRE_TOOLKIT_PROMETHEUS_USERNAME` | Basic auth username |
| `SRE_TOOLKIT_PROMETHEUS_PASSWORD` | Basic auth password |

## Usage

### SLO Calculation with Live Metrics

```bash
# Calculate SLO compliance from Prometheus metrics
sre-toolkit slo calculate --config slo.yaml --source prometheus

# Calculate for a specific service
sre-toolkit slo calculate --config slo.yaml --source prometheus --service api-gateway
```

### How Queries Are Built

The toolkit constructs PromQL queries based on SLO definitions. For an availability SLO:

```yaml
slos:
  - name: "API Availability"
    service: "api-gateway"
    type: "availability"
    target: 99.9
    window: "30d"
    sli:
      metric: "http_requests_total"
      good_filter: 'code=~"2.."'
      total_filter: ""
```

This generates the query:

```promql
sum(rate(http_requests_total{code=~"2.."}[30d])) / sum(rate(http_requests_total[30d]))
```

## Authentication

### No Auth (Development)

```yaml
integrations:
  prometheus:
    url: "http://localhost:9090"
```

### Bearer Token (Production)

```bash
export SRE_TOOLKIT_PROMETHEUS_URL="https://prometheus.example.com"
export SRE_TOOLKIT_PROMETHEUS_TOKEN="eyJhbGciOi..."
```

### Basic Auth

```bash
export SRE_TOOLKIT_PROMETHEUS_URL="https://prometheus.example.com"
export SRE_TOOLKIT_PROMETHEUS_USERNAME="sre-toolkit"
export SRE_TOOLKIT_PROMETHEUS_PASSWORD="secret"
```

### mTLS

```yaml
integrations:
  prometheus:
    url: "https://prometheus.example.com"
    ca_cert: "/etc/ssl/certs/prometheus-ca.pem"
```

## PromQL Examples

### Availability (HTTP Success Rate)

```promql
# 2xx success rate over 30 days
sum(rate(http_requests_total{code=~"2.."}[30d])) /
sum(rate(http_requests_total[30d]))
```

### Latency (P99 < Threshold)

```promql
# Fraction of requests under 300ms
sum(rate(http_request_duration_seconds_bucket{le="0.3"}[30d])) /
sum(rate(http_request_duration_seconds_count[30d]))
```

### Error Rate

```promql
# 5xx error rate
1 - (
  sum(rate(http_requests_total{code=~"5.."}[30d])) /
  sum(rate(http_requests_total[30d]))
)
```

### Multi-Service with Labels

```promql
# Per-service availability
sum by (service) (rate(http_requests_total{code=~"2.."}[30d])) /
sum by (service) (rate(http_requests_total[30d]))
```

## Health Check

The toolkit verifies Prometheus connectivity on startup:

```bash
# Test the connection
curl -s http://prometheus:9090/-/healthy
# Expected: Prometheus Server is Healthy.
```

If the toolkit cannot reach Prometheus, it falls back to offline mode with a warning.

## Troubleshooting

| Issue | Cause | Fix |
|-------|-------|-----|
| `connection refused` | Prometheus not reachable | Check URL and network access |
| `401 Unauthorized` | Missing or invalid credentials | Verify token/username/password |
| `empty query result` | Metric doesn't exist | Check metric name with `promtool` or Prometheus UI |
| `query timeout` | Range too large or cardinality too high | Reduce window or add label filters |

## Further Reading

- [Prometheus HTTP API](https://prometheus.io/docs/prometheus/latest/querying/api/)
- [PromQL Basics](https://prometheus.io/docs/prometheus/latest/querying/basics/)
- [SLO Calculator Guide](../tools/slo-calculator.md)
