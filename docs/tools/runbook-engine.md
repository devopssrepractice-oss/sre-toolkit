# Runbook Engine

The Runbook Engine executes operational runbooks with dry-run support, approval gates, and parameter substitution.

## Concepts

A **runbook** is a structured sequence of steps that codify an operational procedure. Instead of ad-hoc scripts or wiki pages, SRE Toolkit runbooks are:

- **Versioned** — YAML files in your repository
- **Parameterized** — Accept dynamic inputs at runtime
- **Safe** — Dry-run mode prevents accidental execution
- **Gated** — Manual approval steps before critical actions

## Runbook Format

Create YAML files in your `runbooks/` directory:

```yaml
name: restart-service
description: Restart a Kubernetes deployment with health checks
params:
  - name: namespace
    description: Kubernetes namespace
    default: default
  - name: deployment
    description: Deployment name to restart
    required: true
steps:
  - name: check-current-status
    description: Check current deployment status
    type: shell
    command: kubectl get deployment/{{.deployment}} -n {{.namespace}}
    timeout: 30s

  - name: confirm-restart
    description: Confirm restart with operator
    type: manual
    message: "Confirm you want to restart {{.deployment}} in {{.namespace}}"

  - name: perform-restart
    description: Restart the deployment
    type: shell
    command: kubectl rollout restart deployment/{{.deployment}} -n {{.namespace}}
    timeout: 60s

  - name: verify-rollout
    description: Verify the rollout completed successfully
    type: shell
    command: kubectl rollout status deployment/{{.deployment}} -n {{.namespace}} --timeout=120s
    timeout: 180s
```

### Fields

| Field | Required | Description |
|-------|----------|-------------|
| `name` | Yes | Unique runbook identifier |
| `description` | No | Human-readable description |
| `params` | No | Array of parameters |
| `params[].name` | Yes | Parameter name (used in templates as `{{.name}}`) |
| `params[].description` | No | Parameter description |
| `params[].default` | No | Default value if not provided |
| `params[].required` | No | Whether the parameter must be provided |
| `steps` | Yes | Ordered array of execution steps |
| `steps[].name` | Yes | Step identifier |
| `steps[].description` | No | Step description |
| `steps[].type` | Yes | Step type: `shell` or `manual` |
| `steps[].command` | Required for `shell` | Shell command to execute |
| `steps[].message` | Required for `manual` | Message shown for manual approval |
| `steps[].timeout` | No | Step timeout duration (e.g., `30s`, `5m`) |

### Step Types

**`shell`** — Executes a shell command. Requires `--allow-shell` flag or `runbook.allow_shell: true` in config.

**`manual`** — Pauses execution and displays a message for operator confirmation. The operator must type `yes` to continue or `no` to abort.

### Parameter Templates

Parameters use Go template syntax: `{{.param_name}}`

```yaml
command: kubectl scale deployment/{{.deployment}} --replicas={{.replicas}} -n {{.namespace}}
```

## Commands

### List Runbooks

```bash
sre-toolkit runbook list
sre-toolkit runbook list -o json
```

### Validate Runbooks

```bash
sre-toolkit runbook validate
sre-toolkit runbook validate ./runbooks/restart-service.yaml
```

Checks for:

- Required fields on each step
- Valid step types
- Manual steps have `message`
- Shell steps have `command`

### Execute a Runbook

```bash
# Dry-run (preview without executing)
sre-toolkit runbook run restart-service --dry-run --param deployment=api-gateway

# Execute with shell commands enabled
sre-toolkit runbook run restart-service --allow-shell --param deployment=api-gateway

# Multiple parameters
sre-toolkit runbook run scale-deployment \
  --allow-shell \
  --param namespace=production \
  --param deployment=api-gateway \
  --param replicas=5
```

### Execution Output

Each step shows:

- Step number and name
- Step type (shell/manual)
- Execution status (✓ success, ✗ failure)
- Command output (for shell steps)
- Duration

## Security

Shell command execution is disabled by default. Enable it with:

- `--allow-shell` flag (per-invocation)
- `runbook.allow_shell: true` in `.sre-toolkit.yaml` (permanent)

!!! warning
    Only enable shell execution for runbooks you trust. The `--allow-shell` flag permits arbitrary shell command execution.

Always use `--dry-run` first to preview what commands will be executed.

## Best Practices

1. **Always start with `--dry-run`** before executing against production
2. **Use manual gates** before destructive operations (restarts, scaling, data changes)
3. **Set timeouts** on all shell steps to prevent hangs
4. **Parameterize** environment-specific values (namespaces, deployments, replicas)
5. **Version your runbooks** in source control alongside your application code
6. **Validate regularly** as part of CI/CD: `sre-toolkit runbook validate`
