# Architecture

This document describes the SRE Toolkit's internal architecture for contributors.

## Package Structure

```
sre-toolkit/
├── main.go                     # Entry point — calls cmd.Execute()
├── cmd/                        # CLI command definitions (Cobra)
│   ├── root.go                 # Root command, global flags, config init
│   ├── init.go                 # Project initialization
│   ├── version.go              # Version info
│   ├── config.go               # Config display
│   ├── oncall.go               # On-call schedule viewer (PagerDuty API + local config)
│   ├── metrics.go              # Self-observability metrics exporter
│   ├── integrations.go         # Integration health check (Prometheus, Grafana, Slack, PagerDuty)
│   ├── setup.go                # First-time setup wizard
│   ├── slo/                    # SLO Calculator commands
│   │   ├── slo.go              # Parent command
│   │   ├── calculate.go        # slo calculate (offline + live Prometheus)
│   │   ├── burn_rate.go        # slo burn-rate
│   │   ├── list.go             # slo list
│   │   ├── validate.go         # slo validate
│   │   ├── generate_rules.go   # slo generate-rules (Prometheus alert rules from SLOs)
│   │   └── dashboard.go        # slo dashboard (bubbletea TUI)
│   ├── budget/                 # Error Budget Reporter commands
│   │   ├── budget.go           # Parent command
│   │   ├── status.go           # budget status
│   │   ├── report.go           # budget report (JSON/MD + Slack notifications)
│   │   └── alert.go            # budget alert (threshold-based + Slack/Grafana)
│   ├── runbook/                # Runbook Engine commands
│   │   ├── runbook.go          # Parent command
│   │   ├── run.go              # runbook run (--sandbox Docker isolation)
│   │   ├── list.go             # runbook list
│   │   └── validate.go         # runbook validate
│   ├── incident/               # Incident Commander commands
│   │   ├── incident.go         # Parent command
│   │   ├── commands.go         # create, update, resolve, list, timeline, postmortem
│   │   │                       # (wired: Slack + Grafana annotations + PagerDuty auto-resolve)
│   │   ├── escalate.go         # incident escalate (PagerDuty Events API v2)
│   │   └── view.go             # incident view (bubbletea TUI)
│   ├── toil/                   # Toil Tracker commands
│   │   ├── toil.go             # Parent command
│   │   └── commands.go         # log, report (--notify --threshold), analyze, categories
│   └── cloud/                  # Cloud FinOps commands
│       ├── cloud.go            # Parent command
│       ├── quotas.go           # cloud quotas (--all-regions --notify)
│       └── services.go         # cloud services (AWS health)
├── internal/                   # Private implementation packages
│   ├── cli/                    # Shared CLI state
│   │   └── flags.go            # OutputFormat, Verbose, LogFormat
│   ├── config/                 # Configuration loading and validation
│   ├── slo/                    # SLO calculator business logic
│   ├── budget/                 # Error budget computation
│   ├── runbook/                # Runbook loader, validator, execution engine (Docker sandbox)
│   ├── incident/               # Incident manager, postmortem generator
│   ├── toil/                   # Toil tracker, analyzer, reporter
│   ├── cloud/aws/              # AWS SDK v2: quota client, usage fetcher, formatter
│   ├── storage/                # File-based storage backend
│   ├── tui/                    # Charmbracelet TUI components
│   │   ├── styles.go           # Color palette and lipgloss styles
│   │   ├── components.go       # Reusable UI components
│   │   ├── help.go             # Custom cobra help template
│   │   ├── logger.go           # charmbracelet/log integration
│   │   ├── dashboard.go        # Interactive SLO dashboard model
│   │   └── incidents.go        # Interactive incident viewer model
│   └── integrations/           # External service clients
│       ├── prometheus/          # Prometheus PromQL query client
│       ├── grafana/             # Grafana annotation client
│       ├── slack/               # Slack webhook notifier (incidents, budgets, toil, quotas)
│       └── pagerduty/           # PagerDuty Events API v2 + REST API (on-call)
├── pkg/                        # Public API packages
│   ├── models/                 # Shared data models
│   └── output/                 # Output formatting (table, JSON, YAML)
├── examples/                   # Example configs, SLOs, runbooks
├── slos/                       # SLO definition files
├── runbooks/                   # Runbook definition files
├── docs/                       # Documentation (MkDocs source)
└── .github/                    # CI/CD, issue templates, dependabot
```

## Architecture Diagram

```mermaid
graph TB
    subgraph USER["🖥️ User / Terminal"]
        CLI["sre-toolkit CLI"]
    end

    subgraph ENTRY["Entry Point"]
        MAIN["main.go"] --> ROOT["cmd/root.go<br/>(Cobra Root Command)"]
        ROOT --> INITCFG["initConfig()<br/>Viper + .sre-toolkit.yaml"]
    end

    CLI --> MAIN

    subgraph COMMANDS["cmd/ — CLI Commands"]
        SLO_CMD["cmd/slo/<br/>calculate · burn-rate<br/>list · validate · dashboard<br/>generate-rules"]
        BUDGET_CMD["cmd/budget/<br/>status · report · alert"]
        INCIDENT_CMD["cmd/incident/<br/>create · update · resolve<br/>list · timeline · postmortem<br/>escalate · view"]
        RUNBOOK_CMD["cmd/runbook/<br/>run (--sandbox) · list · validate"]
        TOIL_CMD["cmd/toil/<br/>log · report (--notify)<br/>analyze · categories"]
        CLOUD_CMD["cmd/cloud/<br/>quotas (--all-regions --notify)<br/>services"]
        ONCALL_CMD["cmd/oncall.go<br/>On-Call Schedule Viewer"]
        METRICS_CMD["cmd/metrics.go<br/>Self-Observability Exporter"]
        UTIL_CMD["Utility Commands<br/>init · setup · version<br/>integrations · config"]
    end

    ROOT --> SLO_CMD
    ROOT --> BUDGET_CMD
    ROOT --> INCIDENT_CMD
    ROOT --> RUNBOOK_CMD
    ROOT --> TOIL_CMD
    ROOT --> CLOUD_CMD
    ROOT --> ONCALL_CMD
    ROOT --> METRICS_CMD
    ROOT --> UTIL_CMD

    subgraph INTERNAL["internal/ — Business Logic"]
        SLO_CALC["internal/slo/<br/>Calculator<br/>• ErrorBudget<br/>• BurnRate<br/>• MultiWindow<br/>• SLOStatus"]
        BUDGET_RPT["internal/budget/<br/>Reporter<br/>• GenerateReport<br/>• CheckThreshold"]
        INC_MGR["internal/incident/<br/>Manager<br/>• Create · Update<br/>• Resolve · Notes<br/>• Postmortem"]
        RB_ENG["internal/runbook/<br/>Engine<br/>• Load · Execute<br/>• Validate<br/>Steps: shell · http<br/>k8s · manual"]
        TOIL_TRK["internal/toil/<br/>Tracker<br/>• Log · List<br/>• GenerateReport"]
        AWS_CLIENT["internal/cloud/aws/<br/>Client + UsageFetcher<br/>• CheckQuotas<br/>• CheckService<br/>• Direct API calls"]
    end

    SLO_CMD --> SLO_CALC
    BUDGET_CMD --> BUDGET_RPT
    BUDGET_RPT -.->|uses| SLO_CALC
    INCIDENT_CMD --> INC_MGR
    RUNBOOK_CMD --> RB_ENG
    TOIL_CMD --> TOIL_TRK
    CLOUD_CMD --> AWS_CLIENT

    subgraph STORAGE["internal/storage/ — Persistence"]
        STORE_IF["Store interface<br/>Save · Load · List · Delete"]
        FILE_STORE["FileStore<br/>~/.sre-toolkit/data/"]
        INCIDENTS_JSON["incidents/*.json"]
        TOIL_JSON["toil/*.json"]
        EXEC_JSON["runbook-executions/*.json"]
    end

    STORE_IF --> FILE_STORE
    FILE_STORE --> INCIDENTS_JSON
    FILE_STORE --> TOIL_JSON
    FILE_STORE --> EXEC_JSON

    INC_MGR --> STORE_IF
    TOIL_TRK --> STORE_IF

    subgraph INTEGRATIONS["internal/integrations/ — External Services"]
        PROM["prometheus/<br/>Client<br/>• Query PromQL<br/>• QueryRange<br/>• QueryScalar<br/>• HealthCheck"]
        GRAF["grafana/<br/>Client<br/>• CreateAnnotation<br/>• AnnotateIncident<br/>• AnnotateSLOBreach<br/>• HealthCheck"]
        SLACK["slack/<br/>Notifier<br/>• NotifyIncidentCreated<br/>• NotifyIncidentUpdate<br/>• NotifyBudgetAlert<br/>• SendMessage"]
        PAGERDUTY["pagerduty/<br/>Client<br/>• TriggerIncident<br/>• ResolveIncident<br/>• GetOnCalls<br/>Events API v2 + REST API"]
    end

    SLO_CALC -.->|SLI queries| PROM
    INC_MGR -.->|annotations| GRAF
    INC_MGR -.->|notifications| SLACK
    INC_MGR -.->|trigger/resolve| PAGERDUTY
    BUDGET_RPT -.->|alerts| SLACK
    BUDGET_RPT -.->|SLO breach| GRAF
    TOIL_TRK -.->|threshold alerts| SLACK
    ONCALL_CMD -.->|on-call schedules| PAGERDUTY
    CLOUD_CMD -.->|quota breach alerts| SLACK

    subgraph EXTERNAL["External Services"]
        PROM_SRV["Prometheus<br/>/api/v1/query"]
        GRAF_SRV["Grafana<br/>/api/annotations"]
        SLACK_SRV["Slack<br/>Incoming Webhook"]
        PD_SRV["PagerDuty<br/>Events API v2<br/>REST API /oncalls"]
        AWS_SRV["AWS APIs<br/>ServiceQuotas · CloudWatch<br/>EC2 · Lambda · RDS · S3<br/>IAM · ELB · ASG · STS"]
    end

    PROM --> PROM_SRV
    GRAF --> GRAF_SRV
    SLACK --> SLACK_SRV
    PAGERDUTY --> PD_SRV
    AWS_CLIENT --> AWS_SRV

    subgraph SHARED["Shared Packages"]
        MODELS["pkg/models/types.go<br/>SLODefinition · SLOStatus<br/>BurnRateResult · BudgetReport<br/>Incident · Postmortem<br/>Runbook · RunbookExecution<br/>ToilEntry · ToilReport"]
        OUTPUT["pkg/output/<br/>Formatter interface<br/>Table · JSON · YAML"]
        CONFIG["internal/config/<br/>Config struct via Viper<br/>Project · SLO · Runbook<br/>Integrations · Cloud<br/>Storage · Toil"]
        FLAGS["internal/cli/flags.go<br/>OutputFormat · Verbose"]
        TUI["internal/tui/<br/>styles · components<br/>dashboard via Bubbletea<br/>incidents · help"]
    end

    SLO_CMD -.-> TUI
    INCIDENT_CMD -.-> TUI
    INITCFG --> CONFIG
    ROOT --> FLAGS

    subgraph DATA["Configuration & Definition Files"]
        CFG_FILE[".sre-toolkit.yaml"]
        SLO_YAML["slos/*.yaml<br/>SLO definitions"]
        RB_YAML["runbooks/*.yaml<br/>Runbook definitions"]
        ENV_VARS["Environment Variables<br/>SRE_TOOLKIT_*"]
    end

    CONFIG --> CFG_FILE
    CONFIG --> ENV_VARS
    SLO_CALC --> SLO_YAML
    RB_ENG --> RB_YAML

    classDef entry fill:#4F46E5,stroke:#3730A3,color:#fff
    classDef cmd fill:#7C3AED,stroke:#6D28D9,color:#fff
    classDef internal fill:#0891B2,stroke:#0E7490,color:#fff
    classDef storage fill:#059669,stroke:#047857,color:#fff
    classDef integration fill:#D97706,stroke:#B45309,color:#fff
    classDef external fill:#DC2626,stroke:#B91C1C,color:#fff
    classDef shared fill:#6B7280,stroke:#4B5563,color:#fff
    classDef data fill:#8B5CF6,stroke:#7C3AED,color:#fff

    class MAIN,ROOT,INITCFG entry
    class SLO_CMD,BUDGET_CMD,INCIDENT_CMD,RUNBOOK_CMD,TOIL_CMD,CLOUD_CMD,ONCALL_CMD,METRICS_CMD,UTIL_CMD cmd
    class SLO_CALC,BUDGET_RPT,INC_MGR,RB_ENG,TOIL_TRK,AWS_CLIENT internal
    class STORE_IF,FILE_STORE,INCIDENTS_JSON,TOIL_JSON,EXEC_JSON storage
    class PROM,GRAF,SLACK,PAGERDUTY integration
    class PROM_SRV,GRAF_SRV,SLACK_SRV,PD_SRV,AWS_SRV external
    class MODELS,OUTPUT,CONFIG,FLAGS,TUI shared
    class CFG_FILE,SLO_YAML,RB_YAML,ENV_VARS data
```

**Legend:** Solid arrows = direct dependency · Dashed arrows = optional integration (only when configured)

## Data Flow

```
User CLI Input
      │
      ▼
  cmd/ (Cobra)          ← Parse flags, validate args
      │
      ▼
  internal/*            ← Business logic (calculate, validate, execute)
      │
      ├─── internal/integrations/   ← External API calls (Prometheus, Grafana, Slack)
      │
      ├─── internal/storage/        ← Persist data (incidents, toil)
      │
      └─── internal/tui/            ← Format styled output
      │
      ▼
  pkg/output            ← Render table/JSON/YAML
      │
      ▼
  Terminal Output
```

## Key Design Decisions

### Cobra + Viper for CLI

- **Cobra** provides the command tree, flag parsing, and help generation
- **Viper** handles config file loading, environment variables, and flag binding
- Custom help template (`internal/tui/help.go`) replaces Cobra defaults with lipgloss-styled output

### Internal vs Pkg

- `internal/` contains private implementation — not importable by external packages
- `pkg/` contains the public API: data models and output formatting
- This prevents external code from depending on internal details

### File-Based Storage

- Incidents and toil entries are stored as individual JSON files in `~/.sre-toolkit/data/`
- Simple and reliable for single-user CLI usage
- No database dependency needed
- Future: pluggable storage backends (PostgreSQL, DynamoDB)

### Charmbracelet TUI Stack

| Package | Purpose |
|---------|---------|
| `lipgloss` | Styling (colors, borders, padding) for all terminal output |
| `bubbletea` | Interactive TUI models (SLO dashboard, incident viewer) |
| `bubbles` | Pre-built TUI components (spinners, text input) |
| `glamour` | Markdown rendering (postmortem output) |
| `log` | Structured logging with styled output |

### Integration Architecture

Integrations are designed as standalone clients in `internal/integrations/`:

- Each has its own HTTP client with auth support
- Clients are instantiated on-demand (only when configured)
- All clients have unit tests with HTTP mocks
- Configuration uses Viper, secrets via environment variables

| Client | Protocol | Purpose |
|--------|----------|---------|
| **Prometheus** | HTTP GET `/api/v1/query` | PromQL queries for SLI data |
| **Grafana** | HTTP POST `/api/annotations` | Annotations for incidents, SLO breaches, budget alerts |
| **Slack** | HTTP POST (Incoming Webhook) | Rich Block Kit notifications for all alert types |
| **PagerDuty** | HTTP POST Events API v2 + GET REST API | Incident triggers/resolves, on-call schedule queries |
| **AWS** | AWS SDK v2 (IAM credential chain) | Service quota checks, usage monitoring, multi-region |

## Testing Strategy

- **Unit tests** for all `internal/` packages (business logic, storage, integrations)
- **Command tests** for `cmd/` packages (Cobra command execution)
- **No integration tests** — external services are mocked in unit tests
- **Race condition detection** via `-race` flag in CI
- **Coverage target**: 80%+ for new code

## Building from Source

```bash
git clone https://github.com/devopssrepractice/sre-toolkit.git
cd sre-toolkit
make build        # Build binary to bin/sre-toolkit
make test         # Run tests with coverage
make lint         # Run golangci-lint
make docker-build # Build Docker image
```

## Contributing

See [CONTRIBUTING.md](https://github.com/devopssrepractice/sre-toolkit/blob/main/CONTRIBUTING.md) for development setup, code standards, and PR guidelines.
