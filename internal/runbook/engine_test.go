package runbook

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devopssrepractice/sre-toolkit/pkg/models"
)

// =============================================================================
// Engine Tests
// =============================================================================

func TestNewEngine(t *testing.T) {
	e := NewEngine(true, false)
	if e == nil {
		t.Fatal("expected non-nil engine")
	}
	if !e.allowShell {
		t.Error("expected allowShell=true")
	}
	if e.dryRun {
		t.Error("expected dryRun=false")
	}
}

func TestEngine_DryRun(t *testing.T) {
	e := NewEngine(false, true)

	rb := &models.Runbook{
		Name: "test-runbook",
		Steps: []models.RunbookStep{
			{Name: "step1", Type: models.StepShell, Command: "echo hello"},
			{Name: "step2", Type: models.StepManual, Message: "Approve?"},
		},
	}

	exec, err := e.Execute(context.Background(), rb)
	if err != nil {
		t.Fatalf("dry run should succeed: %v", err)
	}
	if exec.Status != "completed" {
		t.Errorf("expected completed, got %q", exec.Status)
	}
	if len(exec.Steps) != 2 {
		t.Fatalf("expected 2 step results, got %d", len(exec.Steps))
	}
	for _, s := range exec.Steps {
		if s.Status != "success" {
			t.Errorf("step %q: expected success, got %q", s.Name, s.Status)
		}
	}
}

func TestEngine_ShellDisabled(t *testing.T) {
	e := NewEngine(false, false) // shell disabled

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "shell-step", Type: models.StepShell, Command: "echo hello"},
		},
	}

	_, err := e.Execute(context.Background(), rb)
	if err == nil {
		t.Fatal("expected error when shell is disabled")
	}
}

func TestEngine_ShellExecution(t *testing.T) {
	e := NewEngine(true, false)

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "echo", Type: models.StepShell, Command: "echo hello"},
		},
	}

	exec, err := e.Execute(context.Background(), rb)
	if err != nil {
		t.Fatalf("shell exec failed: %v", err)
	}
	if exec.Status != "completed" {
		t.Errorf("expected completed, got %q", exec.Status)
	}
	if exec.Steps[0].Output != "hello" {
		t.Errorf("expected output 'hello', got %q", exec.Steps[0].Output)
	}
}

func TestEngine_ShellFailing(t *testing.T) {
	e := NewEngine(true, false)

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "fail", Type: models.StepShell, Command: "exit 1"},
		},
	}

	_, err := e.Execute(context.Background(), rb)
	if err == nil {
		t.Fatal("expected error for failing shell command")
	}
}

func TestEngine_HTTPStep(t *testing.T) {
	// Start a test HTTP server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))
	defer ts.Close()

	e := NewEngine(false, false)
	e.allowLocalHTTP = true // allow localhost for testing

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "http-get", Type: models.StepHTTP, URL: ts.URL, Method: "GET"},
		},
	}

	exec, err := e.Execute(context.Background(), rb)
	if err != nil {
		t.Fatalf("HTTP step failed: %v", err)
	}
	if exec.Steps[0].Status != "success" {
		t.Errorf("expected success, got %q", exec.Steps[0].Status)
	}
}

func TestEngine_HTTPStep_ServerError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	e := NewEngine(false, false)
	e.allowLocalHTTP = true // allow localhost for testing

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "http-fail", Type: models.StepHTTP, URL: ts.URL},
		},
	}

	_, err := e.Execute(context.Background(), rb)
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
}

func TestEngine_HTTPStep_SSRFBlocked(t *testing.T) {
	e := NewEngine(false, false)

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "ssrf-test", Type: models.StepHTTP, URL: "http://169.254.169.254/latest/meta-data/", Method: "GET"},
		},
	}

	exec, err := e.Execute(context.Background(), rb)
	if err == nil && exec.Steps[0].Status == "success" {
		t.Fatal("expected SSRF to be blocked")
	}
}

func TestEngine_K8sStep_NotKubectl(t *testing.T) {
	e := NewEngine(true, false)

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "bad-k8s", Type: models.StepK8s, Command: "rm -rf /"},
		},
	}

	_, err := e.Execute(context.Background(), rb)
	if err == nil {
		t.Fatal("expected error for non-kubectl k8s step")
	}
}

func TestEngine_K8sStep_ShellDisabled(t *testing.T) {
	e := NewEngine(false, false)

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "k8s-step", Type: models.StepK8s, Command: "kubectl get pods"},
		},
	}

	_, err := e.Execute(context.Background(), rb)
	if err == nil {
		t.Fatal("expected error when shell disabled for k8s step")
	}
}

func TestEngine_TemplateExpansion(t *testing.T) {
	e := NewEngine(true, false)
	e.SetParams(map[string]string{
		"name":  "world",
		"count": "42",
	})

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "echo-params", Type: models.StepShell, Command: "echo {{ .name }} {{ .count }}"},
		},
	}

	exec, err := e.Execute(context.Background(), rb)
	if err != nil {
		t.Fatalf("template expansion failed: %v", err)
	}
	if exec.Steps[0].Output != "world 42" {
		t.Errorf("expected 'world 42', got %q", exec.Steps[0].Output)
	}
}

func TestEngine_ContextCancellation(t *testing.T) {
	e := NewEngine(true, false)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	rb := &models.Runbook{
		Name: "test",
		Steps: []models.RunbookStep{
			{Name: "slow", Type: models.StepShell, Command: "sleep 10"},
		},
	}

	_, err := e.Execute(ctx, rb)
	if err == nil {
		t.Fatal("expected error on cancelled context")
	}
}

func TestEngine_ExecutionIDSet(t *testing.T) {
	e := NewEngine(false, true)

	rb := &models.Runbook{
		Name:  "test",
		Steps: []models.RunbookStep{{Name: "s1", Type: models.StepShell, Command: "echo hi"}},
	}

	exec, err := e.Execute(context.Background(), rb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exec.ID == "" {
		t.Error("execution ID should be set")
	}
	if exec.Runbook != "test" {
		t.Errorf("runbook name: %q", exec.Runbook)
	}
	if exec.StartedAt.IsZero() {
		t.Error("started_at should be set")
	}
	if exec.FinishedAt == nil {
		t.Error("finished_at should be set for completed execution")
	}
}

// =============================================================================
// LoadRunbook / ListRunbooks Tests
// =============================================================================

func TestLoadRunbook(t *testing.T) {
	dir := t.TempDir()
	content := `name: test-runbook
description: A test runbook
params:
  - name: env
    default: staging
steps:
  - name: step1
    type: shell
    command: echo hello
  - name: step2
    type: manual
    message: Continue?
rollback:
  - name: rollback1
    type: shell
    command: echo rollback
`
	path := filepath.Join(dir, "test.yaml")
	os.WriteFile(path, []byte(content), 0644)

	rb, err := LoadRunbook(path)
	if err != nil {
		t.Fatalf("LoadRunbook: %v", err)
	}
	if rb.Name != "test-runbook" {
		t.Errorf("name: %q", rb.Name)
	}
	if rb.Description != "A test runbook" {
		t.Errorf("description: %q", rb.Description)
	}
	if len(rb.Params) != 1 {
		t.Fatalf("expected 1 param, got %d", len(rb.Params))
	}
	if rb.Params[0].Name != "env" || rb.Params[0].Default != "staging" {
		t.Errorf("param: %+v", rb.Params[0])
	}
	if len(rb.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(rb.Steps))
	}
	if len(rb.Rollback) != 1 {
		t.Fatalf("expected 1 rollback step, got %d", len(rb.Rollback))
	}
}

func TestLoadRunbook_NonexistentFile(t *testing.T) {
	_, err := LoadRunbook("/nonexistent/path.yaml")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRunbook_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	os.WriteFile(path, []byte("{{not yaml"), 0644)

	_, err := LoadRunbook(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestListRunbooks(t *testing.T) {
	dir := t.TempDir()

	rb1 := `name: runbook-a
steps:
  - name: s1
    type: shell
    command: echo a
`
	rb2 := `name: runbook-b
steps:
  - name: s1
    type: manual
    message: ok?
`
	os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(rb1), 0644)
	os.WriteFile(filepath.Join(dir, "b.yml"), []byte(rb2), 0644)
	os.WriteFile(filepath.Join(dir, "readme.md"), []byte("not a runbook"), 0644)

	runbooks, err := ListRunbooks(dir)
	if err != nil {
		t.Fatalf("ListRunbooks: %v", err)
	}
	if len(runbooks) != 2 {
		t.Fatalf("expected 2 runbooks, got %d", len(runbooks))
	}
}

func TestListRunbooks_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	runbooks, err := ListRunbooks(dir)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(runbooks) != 0 {
		t.Errorf("expected 0, got %d", len(runbooks))
	}
}

func TestListRunbooks_NonexistentDir(t *testing.T) {
	runbooks, err := ListRunbooks("/nonexistent/dir")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if runbooks != nil {
		t.Errorf("expected nil for nonexistent dir")
	}
}

// =============================================================================
// ValidateRunbook Tests
// =============================================================================

func TestValidateRunbook(t *testing.T) {
	t.Run("valid runbook", func(t *testing.T) {
		rb := &models.Runbook{
			Name: "test",
			Steps: []models.RunbookStep{
				{Name: "s1", Type: models.StepShell, Command: "echo hi"},
				{Name: "s2", Type: models.StepHTTP, URL: "http://example.com"},
				{Name: "s3", Type: models.StepManual, Message: "Continue?"},
				{Name: "s4", Type: models.StepK8s, Command: "kubectl get pods"},
			},
		}
		errs := ValidateRunbook(rb)
		if len(errs) != 0 {
			t.Errorf("expected 0 errors, got: %v", errs)
		}
	})

	t.Run("empty name", func(t *testing.T) {
		rb := &models.Runbook{Steps: []models.RunbookStep{{Name: "s", Type: models.StepShell, Command: "echo"}}}
		errs := ValidateRunbook(rb)
		found := false
		for _, e := range errs {
			if e == "name is required" {
				found = true
			}
		}
		if !found {
			t.Errorf("expected 'name is required', got: %v", errs)
		}
	})

	t.Run("no steps", func(t *testing.T) {
		rb := &models.Runbook{Name: "test"}
		errs := ValidateRunbook(rb)
		found := false
		for _, e := range errs {
			if e == "at least one step is required" {
				found = true
			}
		}
		if !found {
			t.Errorf("expected step error, got: %v", errs)
		}
	})

	t.Run("shell step missing command", func(t *testing.T) {
		rb := &models.Runbook{
			Name:  "test",
			Steps: []models.RunbookStep{{Name: "s1", Type: models.StepShell}},
		}
		errs := ValidateRunbook(rb)
		if len(errs) != 1 {
			t.Errorf("expected 1 error, got %d: %v", len(errs), errs)
		}
	})

	t.Run("http step missing url", func(t *testing.T) {
		rb := &models.Runbook{
			Name:  "test",
			Steps: []models.RunbookStep{{Name: "s1", Type: models.StepHTTP}},
		}
		errs := ValidateRunbook(rb)
		if len(errs) != 1 {
			t.Errorf("expected 1 error, got %d: %v", len(errs), errs)
		}
	})

	t.Run("manual step missing message", func(t *testing.T) {
		rb := &models.Runbook{
			Name:  "test",
			Steps: []models.RunbookStep{{Name: "s1", Type: models.StepManual}},
		}
		errs := ValidateRunbook(rb)
		if len(errs) != 1 {
			t.Errorf("expected 1 error, got %d: %v", len(errs), errs)
		}
	})

	t.Run("k8s step missing command", func(t *testing.T) {
		rb := &models.Runbook{
			Name:  "test",
			Steps: []models.RunbookStep{{Name: "s1", Type: models.StepK8s}},
		}
		errs := ValidateRunbook(rb)
		if len(errs) != 1 {
			t.Errorf("expected 1 error, got %d: %v", len(errs), errs)
		}
	})

	t.Run("unknown step type", func(t *testing.T) {
		rb := &models.Runbook{
			Name:  "test",
			Steps: []models.RunbookStep{{Name: "s1", Type: "unknown"}},
		}
		errs := ValidateRunbook(rb)
		if len(errs) != 1 {
			t.Errorf("expected 1 error, got %d: %v", len(errs), errs)
		}
	})

	t.Run("step without name", func(t *testing.T) {
		rb := &models.Runbook{
			Name:  "test",
			Steps: []models.RunbookStep{{Type: models.StepShell, Command: "echo hi"}},
		}
		errs := ValidateRunbook(rb)
		if len(errs) != 1 {
			t.Errorf("expected 1 error, got %d: %v", len(errs), errs)
		}
	})

	t.Run("multiple errors", func(t *testing.T) {
		rb := &models.Runbook{
			Steps: []models.RunbookStep{
				{Type: models.StepShell},               // missing name + command
				{Name: "s2", Type: models.StepHTTP},    // missing url
			},
		}
		errs := ValidateRunbook(rb)
		if len(errs) < 4 {
			t.Errorf("expected >= 4 errors, got %d: %v", len(errs), errs)
		}
	})

	t.Run("dangerous shell command warning", func(t *testing.T) {
		rb := &models.Runbook{
			Name: "dangerous",
			Steps: []models.RunbookStep{
				{Name: "nuke", Type: models.StepShell, Command: "rm -rf /"},
			},
		}
		errs := ValidateRunbook(rb)
		if len(errs) == 0 {
			t.Error("expected warning for dangerous command, got none")
		}
		found := false
		for _, e := range errs {
			if strings.Contains(e, "WARNING") {
				found = true
			}
		}
		if !found {
			t.Errorf("expected WARNING in errors, got: %v", errs)
		}
	})

	t.Run("safe shell command no warning", func(t *testing.T) {
		rb := &models.Runbook{
			Name: "safe",
			Steps: []models.RunbookStep{
				{Name: "check", Type: models.StepShell, Command: "echo hello"},
			},
		}
		errs := ValidateRunbook(rb)
		if len(errs) != 0 {
			t.Errorf("expected 0 errors for safe command, got: %v", errs)
		}
	})
}
