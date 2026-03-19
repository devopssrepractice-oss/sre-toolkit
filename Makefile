# ─────────────────────────────────────────────────────────────────────────────
# SRE Toolkit — Build System
# Powered by SanShivaSHELL · https://sanshivashell.app
# ─────────────────────────────────────────────────────────────────────────────

APP_NAME    := sre-toolkit
MODULE      := github.com/devopssrepractice-oss/sre-toolkit
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
GIT_COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE  ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS     := -s -w \
	-X $(MODULE)/cmd.Version=$(VERSION) \
	-X $(MODULE)/cmd.GitCommit=$(GIT_COMMIT) \
	-X $(MODULE)/cmd.BuildDate=$(BUILD_DATE)

DIST_DIR    := dist

.PHONY: build test lint clean install docker-build release security \
	build-all build-linux-amd64 build-linux-arm64 \
	build-darwin-amd64 build-darwin-arm64 \
	build-windows-amd64 build-windows-arm64 \
	checksums release-archives fmt vet test-verbose \
	test-fuzz security-gosec security-trivy coverage-check help

# ─────────────────────────────────────────────────────────────────────────────
# Build — native platform
# ─────────────────────────────────────────────────────────────────────────────

## build: Build the sre-toolkit binary for the current platform
build:
	@echo "▸ Building $(APP_NAME) $(VERSION)"
	go build -ldflags "$(LDFLAGS)" -o bin/$(APP_NAME) .
	@echo "✓ bin/$(APP_NAME)"

## install: Install sre-toolkit to $$GOPATH/bin
install:
	@echo "▸ Installing $(APP_NAME) to GOPATH/bin"
	go install -ldflags "$(LDFLAGS)" .
	@echo "✓ $(APP_NAME) installed"

# ─────────────────────────────────────────────────────────────────────────────
# Build — cross-platform (Linux, macOS, Windows × amd64 + arm64)
# ─────────────────────────────────────────────────────────────────────────────

## build-all: Build for Linux, macOS, and Windows (amd64 + arm64)
build-all: clean-dist
	@echo "▸ Building $(APP_NAME) $(VERSION) for all platforms"
	@echo "  Commit: $(GIT_COMMIT)  Built: $(BUILD_DATE)"
	@echo ""
	@$(MAKE) --no-print-directory \
		build-linux-amd64 build-linux-arm64 \
		build-darwin-amd64 build-darwin-arm64 \
		build-windows-amd64 build-windows-arm64
	@echo ""
	@echo "✓ All builds complete — $(DIST_DIR)/"
	@ls -lh $(DIST_DIR)/

build-linux-amd64:
	@echo "  → linux/amd64"
	@GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 .

build-linux-arm64:
	@echo "  → linux/arm64"
	@GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-linux-arm64 .

build-darwin-amd64:
	@echo "  → darwin/amd64 (macOS Intel)"
	@GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-darwin-amd64 .

build-darwin-arm64:
	@echo "  → darwin/arm64 (macOS Apple Silicon)"
	@GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-darwin-arm64 .

build-windows-amd64:
	@echo "  → windows/amd64"
	@GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe .

build-windows-arm64:
	@echo "  → windows/arm64"
	@GOOS=windows GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-windows-arm64.exe .

# ─────────────────────────────────────────────────────────────────────────────
# Release — build + compress + SHA-256 checksums
# ─────────────────────────────────────────────────────────────────────────────

## release-archives: Build all platforms, create .tar.gz / .zip archives + checksums
release-archives: build-all
	@echo ""
	@echo "▸ Creating release archives"
	@cd $(DIST_DIR) && for f in $(APP_NAME)-linux-* $(APP_NAME)-darwin-*; do \
		[ -f "$$f" ] && tar czf "$$f.tar.gz" "$$f" && rm "$$f" && echo "  → $$f.tar.gz"; \
	done
	@cd $(DIST_DIR) && for f in $(APP_NAME)-windows-*.exe; do \
		[ -f "$$f" ] && zip -q "$${f%.exe}.zip" "$$f" && rm "$$f" && echo "  → $${f%.exe}.zip"; \
	done
	@$(MAKE) --no-print-directory checksums
	@echo ""
	@echo "✓ Release artifacts:"
	@ls -lh $(DIST_DIR)/

checksums:
	@echo "▸ Generating SHA-256 checksums"
	@cd $(DIST_DIR) && shasum -a 256 $(APP_NAME)-* > checksums.txt
	@echo "  → $(DIST_DIR)/checksums.txt"

## release: Build release with GoReleaser (snapshot)
release:
	goreleaser release --snapshot --clean

# ─────────────────────────────────────────────────────────────────────────────
# Test & Quality
# ─────────────────────────────────────────────────────────────────────────────

## test: Run all tests with coverage
test:
	@echo "▸ Running tests"
	go test ./... -cover -race -count=1

## test-verbose: Run tests with verbose output
test-verbose:
	@echo "▸ Running tests (verbose)"
	go test ./... -cover -race -count=1 -v

## test-coverage: Run tests and generate coverage report
test-coverage:
	@echo "▸ Running tests with coverage"
	go test ./... -coverprofile=coverage.out -race -count=1
	go tool cover -func=coverage.out
	@echo "  → coverage.out"

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## fmt: Format code
fmt:
	gofmt -s -w .

## vet: Run go vet
vet:
	go vet ./...

## security: Run vulnerability scanner
security:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

## security-gosec: Run Go security checker
security-gosec:
	@echo "▸ Running gosec"
	go run github.com/securego/gosec/v2/cmd/gosec@latest -quiet ./...

## security-trivy: Scan Docker image for vulnerabilities
security-trivy:
	@echo "▸ Running trivy on Docker image"
	trivy image --severity HIGH,CRITICAL $(APP_NAME):latest

## test-fuzz: Run fuzz tests for 30 seconds each
test-fuzz:
	@echo "▸ Running fuzz tests"
	go test ./internal/runbook/ -fuzz=FuzzExpandTemplate -fuzztime=30s
	go test ./internal/runbook/ -fuzz=FuzzValidateShellParam -fuzztime=30s
	go test ./internal/runbook/ -fuzz=FuzzValidateShellCommand -fuzztime=30s

## coverage-check: Run tests and enforce minimum coverage threshold
COVERAGE_THRESHOLD ?= 50
coverage-check:
	@echo "▸ Checking test coverage (minimum: $(COVERAGE_THRESHOLD)%%)"
	@go test ./... -coverprofile=coverage.out -covermode=atomic -race -count=1 > /dev/null 2>&1
	@TOTAL=$$(go tool cover -func=coverage.out | grep total: | awk '{print $$3}' | sed 's/%//'); \
	echo "  Total coverage: $${TOTAL}%%"; \
	if [ $$(echo "$${TOTAL} < $(COVERAGE_THRESHOLD)" | bc) -eq 1 ]; then \
		echo "  ✗ Coverage $${TOTAL}%% is below threshold $(COVERAGE_THRESHOLD)%%"; \
		exit 1; \
	else \
		echo "  ✓ Coverage meets threshold"; \
	fi

# ─────────────────────────────────────────────────────────────────────────────
# Docker
# ─────────────────────────────────────────────────────────────────────────────

## docker-build: Build Docker image
docker-build:
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(APP_NAME):$(VERSION) \
		-t $(APP_NAME):latest \
		.

# ─────────────────────────────────────────────────────────────────────────────
# Cleanup
# ─────────────────────────────────────────────────────────────────────────────

## clean: Remove all build artifacts
clean:
	rm -rf bin/ dist/ coverage.out

clean-dist:
	@rm -rf $(DIST_DIR)
	@mkdir -p $(DIST_DIR)

# ─────────────────────────────────────────────────────────────────────────────
# Help
# ─────────────────────────────────────────────────────────────────────────────

## help: Show this help
help:
	@echo ""
	@echo "  SRE Toolkit — Build System"
	@echo "  Powered by SanShivaSHELL · https://sanshivashell.app"
	@echo ""
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'
	@echo ""
