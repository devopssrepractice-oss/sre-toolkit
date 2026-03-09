package runbook

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"gopkg.in/yaml.v3"
)

var (
	stepStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#06B6D4"))
	successStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#10B981"))
	failStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#EF4444"))
	warnStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F59E0B"))
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280"))
)

// Engine executes runbooks with step-by-step progression.
type Engine struct {
	allowShell     bool
	allowLocalHTTP bool // for testing only — allows HTTP to localhost/private IPs
	dryRun         bool
	sandbox        bool   // run shell commands in Docker container
	sandboxImage   string // Docker image for sandbox execution
	params         map[string]string
}

// NewEngine creates a new runbook execution engine.
func NewEngine(allowShell, dryRun bool) *Engine {
	return &Engine{
		allowShell:   allowShell,
		dryRun:       dryRun,
		sandboxImage: "alpine:latest",
		params:       make(map[string]string),
	}
}

// WithSandbox enables Docker sandbox mode.
func (e *Engine) WithSandbox(image string) *Engine {
	e.sandbox = true
	if image != "" {
		e.sandboxImage = image
	}
	return e
}

// SetParams sets the execution parameters.
func (e *Engine) SetParams(params map[string]string) {
	e.params = params
}

// LoadRunbook reads and parses a runbook YAML file.
func LoadRunbook(path string) (*models.Runbook, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- path from config-defined runbook directory
	if err != nil {
		return nil, fmt.Errorf("reading runbook: %w", err)
	}

	var rb models.Runbook
	if err := yaml.Unmarshal(data, &rb); err != nil {
		return nil, fmt.Errorf("parsing runbook: %w", err)
	}

	return &rb, nil
}

// ListRunbooks discovers available runbooks in a directory.
// dir is sourced from validated config (runbook.definitions_dir), not user input.
func ListRunbooks(dir string) ([]models.Runbook, error) {
	entries, err := os.ReadDir(dir) // #nosec G304 -- path from config, not user input
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var runbooks []models.Runbook
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := filepath.Ext(entry.Name())
		if ext != ".yaml" && ext != ".yml" {
			continue
		}

		rb, err := LoadRunbook(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue // skip invalid runbooks in listing
		}
		runbooks = append(runbooks, *rb)
	}

	return runbooks, nil
}

// ValidateRunbook checks a runbook for errors.
func ValidateRunbook(rb *models.Runbook) []string {
	var errs []string

	if rb.Name == "" {
		errs = append(errs, "name is required")
	}
	if len(rb.Steps) == 0 {
		errs = append(errs, "at least one step is required")
	}

	for i, step := range rb.Steps {
		if step.Name == "" {
			errs = append(errs, fmt.Sprintf("step %d: name is required", i+1))
		}
		switch step.Type {
		case models.StepShell:
			if step.Command == "" {
				errs = append(errs, fmt.Sprintf("step %d (%s): command is required for shell step", i+1, step.Name))
			} else if warnings := validateShellCommand(step.Command); len(warnings) > 0 {
				for _, w := range warnings {
					errs = append(errs, fmt.Sprintf("step %d (%s): WARNING: %s", i+1, step.Name, w))
				}
			}
		case models.StepHTTP:
			if step.URL == "" {
				errs = append(errs, fmt.Sprintf("step %d (%s): url is required for http step", i+1, step.Name))
			}
		case models.StepManual:
			if step.Message == "" {
				errs = append(errs, fmt.Sprintf("step %d (%s): message is required for manual step", i+1, step.Name))
			}
		case models.StepK8s:
			if step.Command == "" {
				errs = append(errs, fmt.Sprintf("step %d (%s): command is required for k8s step", i+1, step.Name))
			}
		default:
			errs = append(errs, fmt.Sprintf("step %d (%s): unknown type %q", i+1, step.Name, step.Type))
		}
	}

	return errs
}

// validateShellCommand checks a shell command for potentially dangerous patterns.
func validateShellCommand(cmd string) []string {
	var warnings []string

	dangerousPatterns := []struct {
		pattern string
		message string
	}{
		{"rm -rf /", "destructive command targeting root filesystem"},
		{"rm -rf /*", "destructive command targeting root filesystem"},
		{":(){", "possible fork bomb detected"},
		{"mkfs.", "filesystem format command detected"},
		{"dd if=", "raw disk write command detected — verify target device"},
		{"> /dev/sd", "writing directly to block device"},
		{"chmod 777", "overly permissive file permissions"},
	}

	// Pipe-to-shell patterns (match curl/wget ... | sh/bash with anything in between)
	pipePatterns := []struct {
		source  string
		shell   string
		message string
	}{
		{"curl", "sh", "piping remote script to shell — verify source"},
		{"curl", "bash", "piping remote script to shell — verify source"},
		{"wget", "sh", "piping remote script to shell — verify source"},
		{"wget", "bash", "piping remote script to shell — verify source"},
	}

	lower := strings.ToLower(cmd)
	for _, p := range dangerousPatterns {
		if strings.Contains(lower, p.pattern) {
			warnings = append(warnings, p.message)
		}
	}

	for _, pp := range pipePatterns {
		if strings.Contains(lower, pp.source) && strings.Contains(lower, "| "+pp.shell) {
			warnings = append(warnings, pp.message)
		}
	}

	return warnings
}

// Execute runs all steps in a runbook.
func (e *Engine) Execute(ctx context.Context, rb *models.Runbook) (*models.RunbookExecution, error) {
	execution := &models.RunbookExecution{
		ID:        fmt.Sprintf("exec-%d", time.Now().Unix()),
		Runbook:   rb.Name,
		Params:    e.params,
		Status:    "running",
		StartedAt: time.Now(),
	}

	for i, step := range rb.Steps {
		fmt.Printf("\n%s %s\n",
			stepStyle.Render(fmt.Sprintf("── Step %d/%d:", i+1, len(rb.Steps))),
			fmt.Sprintf("%s %s", step.Name, dimStyle.Render("("+string(step.Type)+")")))

		result := e.executeStep(ctx, step)
		execution.Steps = append(execution.Steps, result)

		if result.Status == "failed" {
			execution.Status = "failed"
			fmt.Printf("   %s\n", failStyle.Render("✗ FAILED: "+result.Error))

			// Attempt rollback if available
			if len(rb.Rollback) > 0 {
				fmt.Println("\n" + warnStyle.Render("🔄 Executing rollback steps..."))
				for j, rollbackStep := range rb.Rollback {
					fmt.Printf("\n%s %s\n",
						warnStyle.Render(fmt.Sprintf("── Rollback %d/%d:", j+1, len(rb.Rollback))),
						rollbackStep.Name)
					rResult := e.executeStep(ctx, rollbackStep)
					if rResult.Status == "failed" {
						fmt.Printf("   %s\n", warnStyle.Render("⚠️  Rollback step failed: "+rResult.Error))
					}
				}
				execution.Status = "rolled_back"
			}

			now := time.Now()
			execution.FinishedAt = &now
			return execution, fmt.Errorf("step %d (%s) failed: %s", i+1, step.Name, result.Error)
		}

		fmt.Printf("   %s\n", successStyle.Render(fmt.Sprintf("✓ Success (%s)", result.Duration)))
		if result.Output != "" {
			// Truncate output for display
			output := result.Output
			if len(output) > 500 {
				output = output[:500] + "...(truncated)"
			}
			fmt.Printf("   %s\n", dimStyle.Render("Output: "+output))
		}
	}

	execution.Status = "completed"
	now := time.Now()
	execution.FinishedAt = &now

	fmt.Printf("\n%s\n", successStyle.Render(fmt.Sprintf("✓ Runbook %q completed successfully", rb.Name)))
	return execution, nil
}

func (e *Engine) executeStep(ctx context.Context, step models.RunbookStep) models.StepResult {
	start := time.Now()

	if e.dryRun {
		return models.StepResult{
			Name:     step.Name,
			Status:   "success",
			Output:   "[DRY RUN] Would execute: " + stepSummary(step),
			Duration: time.Since(start),
		}
	}

	var result models.StepResult
	result.Name = step.Name

	switch step.Type {
	case models.StepShell:
		result = e.executeShell(ctx, step)
	case models.StepHTTP:
		result = e.executeHTTP(ctx, step)
	case models.StepManual:
		result = e.executeManual(step)
	case models.StepK8s:
		result = e.executeK8s(ctx, step)
	default:
		result.Status = "failed"
		result.Error = fmt.Sprintf("unknown step type: %s", step.Type)
	}

	result.Duration = time.Since(start)
	return result
}

// shellMetaChars are characters that enable shell injection when interpolated.
var shellMetaChars = regexp.MustCompile(`[;|&$` + "`" + `\(\){}\[\]!<>\n\r]`)

// validateShellParam checks that a parameter value is safe for use in shell commands.
// Returns an error if the value contains shell metacharacters.
func validateShellParam(key, value string) error {
	if shellMetaChars.MatchString(value) {
		return fmt.Errorf("parameter %q contains unsafe shell characters: only alphanumeric, spaces, hyphens, underscores, dots, forward slashes, colons, and equals signs are allowed", key)
	}
	return nil
}

func (e *Engine) executeShell(ctx context.Context, step models.RunbookStep) models.StepResult {
	if !e.allowShell {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Error:  "shell execution is disabled. Use --allow-shell or set runbook.allow_shell: true in config",
		}
	}

	// Security: validate all parameters before template expansion to prevent
	// command injection via user-supplied --param values.
	for k, v := range e.params {
		if err := validateShellParam(k, v); err != nil {
			return models.StepResult{
				Name:   step.Name,
				Status: "failed",
				Error:  fmt.Sprintf("security: %s", err),
			}
		}
	}

	command := e.expandTemplate(step.Command)

	// Sandbox mode: run in Docker container
	if e.sandbox {
		return e.executeShellSandbox(ctx, step.Name, command)
	}

	// Security: pass parameters as environment variables in addition to
	// template expansion, so runbooks can use $PARAM_name safely.
	cmd := exec.CommandContext(ctx, "sh", "-c", command) // #nosec G204 -- runbook execution requires --allow-shell flag
	cmd.Env = os.Environ()
	for k, v := range e.params {
		cmd.Env = append(cmd.Env, fmt.Sprintf("PARAM_%s=%s", strings.ToUpper(k), v))
	}
	output, err := cmd.CombinedOutput()

	if err != nil {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Output: string(output),
			Error:  err.Error(),
		}
	}

	return models.StepResult{
		Name:   step.Name,
		Status: "success",
		Output: strings.TrimSpace(string(output)),
	}
}

// executeShellSandbox runs a shell command inside a Docker container.
func (e *Engine) executeShellSandbox(ctx context.Context, stepName, command string) models.StepResult {
	// Build Docker run command with:
	// --rm: auto-remove container
	// --network none: no network access for isolation
	// --read-only: read-only root filesystem
	// --memory 256m: limit memory
	// --cpus 0.5: limit CPU
	args := []string{
		"run", "--rm",
		"--network", "none",
		"--read-only",
		"--memory", "256m",
		"--cpus", "0.5",
	}

	// Pass parameters as environment variables
	for k, v := range e.params {
		args = append(args, "-e", fmt.Sprintf("PARAM_%s=%s", strings.ToUpper(k), v))
	}

	args = append(args, e.sandboxImage, "sh", "-c", command)

	cmd := exec.CommandContext(ctx, "docker", args...)
	output, err := cmd.CombinedOutput()

	if err != nil {
		return models.StepResult{
			Name:   stepName,
			Status: "failed",
			Output: string(output),
			Error:  fmt.Sprintf("sandbox: %s", err),
		}
	}

	return models.StepResult{
		Name:   stepName,
		Status: "success",
		Output: strings.TrimSpace(string(output)),
	}
}

// isPrivateIP returns true if the IP address is in a private/loopback/link-local range.
// This is used to prevent SSRF attacks via HTTP runbook steps.
func isPrivateIP(ip net.IP) bool {
	privateRanges := []struct {
		network string
	}{
		{"10.0.0.0/8"},
		{"172.16.0.0/12"},
		{"192.168.0.0/16"},
		{"127.0.0.0/8"},
		{"169.254.0.0/16"},
		{"::1/128"},
		{"fc00::/7"},
		{"fe80::/10"},
	}
	for _, r := range privateRanges {
		_, cidr, err := net.ParseCIDR(r.network)
		if err != nil {
			continue
		}
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// validateHTTPURL checks that a URL is safe for HTTP requests (no SSRF).
func validateHTTPURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme %q: only http and https are allowed", parsed.Scheme)
	}

	hostname := parsed.Hostname()
	if hostname == "" {
		return fmt.Errorf("URL must have a hostname")
	}

	// Check for direct IP usage
	if ip := net.ParseIP(hostname); ip != nil {
		if isPrivateIP(ip) {
			return fmt.Errorf("SSRF protection: requests to private/internal IP addresses are blocked")
		}
		return nil
	}

	// Resolve hostname and check all IPs
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return fmt.Errorf("DNS resolution failed for %q: %w", hostname, err)
	}
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return fmt.Errorf("SSRF protection: hostname %q resolves to private IP %s", hostname, ip)
		}
	}

	return nil
}

func (e *Engine) executeHTTP(ctx context.Context, step models.RunbookStep) models.StepResult {
	method := step.Method
	if method == "" {
		method = http.MethodGet
	}

	urlStr := e.expandTemplate(step.URL)
	body := e.expandTemplate(step.Body)

	// Security: validate URL to prevent SSRF attacks
	if !e.allowLocalHTTP {
		if err := validateHTTPURL(urlStr); err != nil {
			return models.StepResult{
				Name:   step.Name,
				Status: "failed",
				Error:  fmt.Sprintf("security: %s", err),
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, urlStr, strings.NewReader(body))
	if err != nil {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Error:  fmt.Sprintf("creating request: %s", err),
		}
	}

	// Security: do not follow redirects to private IPs
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	if !e.allowLocalHTTP {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			if err := validateHTTPURL(req.URL.String()); err != nil {
				return fmt.Errorf("redirect blocked: %w", err)
			}
			return nil
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Error:  fmt.Sprintf("executing request: %s", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Error:  fmt.Sprintf("HTTP %d", resp.StatusCode),
		}
	}

	return models.StepResult{
		Name:   step.Name,
		Status: "success",
		Output: fmt.Sprintf("HTTP %d %s", resp.StatusCode, resp.Status),
	}
}

func (e *Engine) executeManual(step models.RunbookStep) models.StepResult {
	message := e.expandTemplate(step.Message)
	fmt.Printf("   %s\n", warnStyle.Render("⏸  "+message))
	fmt.Printf("   %s ", stepStyle.Render("Continue? [y/N/skip]:"))

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	switch input {
	case "y", "yes":
		return models.StepResult{
			Name:   step.Name,
			Status: "success",
			Output: "Approved",
		}
	case "skip", "s":
		return models.StepResult{
			Name:   step.Name,
			Status: "skipped",
			Output: "Skipped by user",
		}
	default:
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Error:  "Rejected by user",
		}
	}
}

// shellOperators are patterns that indicate shell chaining/piping in a kubectl command.
var shellOperators = regexp.MustCompile(`[;|&` + "`" + `\$\(]`)

func (e *Engine) executeK8s(ctx context.Context, step models.RunbookStep) models.StepResult {
	if !e.allowShell {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Error:  "shell execution is disabled (required for kubectl). Use --allow-shell",
		}
	}

	// Security: validate parameters before expansion
	for k, v := range e.params {
		if err := validateShellParam(k, v); err != nil {
			return models.StepResult{
				Name:   step.Name,
				Status: "failed",
				Error:  fmt.Sprintf("security: %s", err),
			}
		}
	}

	command := e.expandTemplate(step.Command)
	trimmed := strings.TrimSpace(command)

	// Security: ensure the command is a single kubectl invocation — no chaining.
	if !strings.HasPrefix(trimmed, "kubectl") {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Error:  "k8s steps must use kubectl commands",
		}
	}

	// Security: reject shell operators that could chain additional commands.
	// Remove the "kubectl" prefix before checking, since we've already validated it.
	rest := trimmed[len("kubectl"):]
	if shellOperators.MatchString(rest) {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Error:  "security: k8s steps must not contain shell operators (;, |, &, `, $()). Use separate steps instead",
		}
	}

	// Security: execute kubectl directly instead of via sh -c to prevent shell injection.
	// Split the command into args and execute kubectl binary directly.
	args := strings.Fields(trimmed)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...) // #nosec G204 -- args validated above, shell operators rejected
	cmd.Env = os.Environ()
	for k, v := range e.params {
		cmd.Env = append(cmd.Env, fmt.Sprintf("PARAM_%s=%s", strings.ToUpper(k), v))
	}
	output, err := cmd.CombinedOutput()

	if err != nil {
		return models.StepResult{
			Name:   step.Name,
			Status: "failed",
			Output: string(output),
			Error:  err.Error(),
		}
	}

	return models.StepResult{
		Name:   step.Name,
		Status: "success",
		Output: strings.TrimSpace(string(output)),
	}
}

func (e *Engine) expandTemplate(text string) string {
	tmpl, err := template.New("step").Parse(text)
	if err != nil {
		return text
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, e.params); err != nil {
		return text
	}
	return buf.String()
}

func stepSummary(step models.RunbookStep) string {
	switch step.Type {
	case models.StepShell:
		return fmt.Sprintf("shell: %s", step.Command)
	case models.StepHTTP:
		return fmt.Sprintf("http: %s %s", step.Method, step.URL)
	case models.StepManual:
		return fmt.Sprintf("manual: %s", step.Message)
	case models.StepK8s:
		return fmt.Sprintf("k8s: %s", step.Command)
	default:
		return string(step.Type)
	}
}
