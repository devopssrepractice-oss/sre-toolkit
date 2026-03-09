# Contributing to SRE Toolkit

Thank you for your interest in contributing to SRE Toolkit! This document provides guidelines and information for contributors.

## Getting Started

### Prerequisites

- Go 1.22 or later
- Git
- Make (optional, but recommended)

### Development Setup

```bash
# Clone the repository
git clone https://github.com/devopssrepractice/sre-toolkit.git
cd sre-toolkit

# Install dependencies
go mod download

# Build
make build

# Run tests
make test

# Run linter (requires golangci-lint)
make lint
```

### Project Structure

```
├── main.go              # Entry point
├── cmd/                 # CLI commands (Cobra)
│   ├── root.go          # Root command, global flags
│   ├── slo/             # SLO Calculator commands
│   ├── budget/          # Error Budget Reporter commands
│   ├── runbook/         # Runbook Engine commands
│   ├── incident/        # Incident Commander commands
│   └── toil/            # Toil Tracker commands
├── internal/            # Private implementation
│   ├── config/          # Configuration management
│   ├── slo/             # SLO calculation logic
│   ├── budget/          # Budget reporting logic
│   ├── runbook/         # Runbook execution engine
│   ├── incident/        # Incident management
│   ├── toil/            # Toil tracking
│   ├── integrations/    # External service clients
│   └── storage/         # Data persistence
├── pkg/                 # Public API
│   ├── models/          # Shared data types
│   └── output/          # Output formatters
├── examples/            # Example configurations
└── docs/                # Documentation
```

## How to Contribute

### Reporting Issues

- Use GitHub Issues to report bugs or request features
- Include steps to reproduce for bugs
- Provide your Go version and OS

### Pull Requests

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Write your code with tests
4. Run `make test` and `make lint`
5. Commit with conventional commit messages
6. Push and create a Pull Request

### Commit Messages

We use conventional commit messages:

```
feat: add new SLO validation rule
fix: correct burn rate calculation for edge case
docs: update getting started guide
test: add tests for toil analyzer
refactor: simplify incident state machine
```

### Code Standards

- Follow Go conventions and idioms
- Run `gofmt` before committing
- Add tests for new functionality (target 80%+ coverage)
- Keep functions focused and well-named
- Use the `internal/` package for private implementation details
- Export only what's necessary in `pkg/`

### Testing

```bash
# Run all tests
make test

# Run tests with verbose output
make test-verbose

# Run a specific package's tests
go test ./internal/slo/... -v
```

## License

By contributing, you agree that your contributions will be licensed under the Apache License 2.0.
