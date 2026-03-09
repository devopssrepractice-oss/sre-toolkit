package config

import (
	"testing"
	"time"

	"github.com/spf13/viper"
)

func TestLoad_Defaults(t *testing.T) {
	viper.Reset()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.SLO.DefinitionsDir != "./slos" {
		t.Errorf("SLO.DefinitionsDir = %q, want './slos'", cfg.SLO.DefinitionsDir)
	}
	if cfg.Runbook.DefinitionsDir != "./runbooks" {
		t.Errorf("Runbook.DefinitionsDir = %q, want './runbooks'", cfg.Runbook.DefinitionsDir)
	}
	if cfg.Storage.Type != "file" {
		t.Errorf("Storage.Type = %q, want 'file'", cfg.Storage.Type)
	}
	if cfg.Storage.Path != "~/.sre-toolkit/data" {
		t.Errorf("Storage.Path = %q, want '~/.sre-toolkit/data'", cfg.Storage.Path)
	}
	if cfg.Integrations.Prometheus.Timeout != 30*time.Second {
		t.Errorf("Prometheus.Timeout = %v, want 30s", cfg.Integrations.Prometheus.Timeout)
	}
	expected := []string{"deployment", "monitoring", "capacity", "access-management", "incident-response", "config-changes", "on-call"}
	if len(cfg.Toil.Categories) != len(expected) {
		t.Fatalf("Toil.Categories len = %d, want %d", len(cfg.Toil.Categories), len(expected))
	}
	for i, c := range expected {
		if cfg.Toil.Categories[i] != c {
			t.Errorf("Toil.Categories[%d] = %q, want %q", i, cfg.Toil.Categories[i], c)
		}
	}
}

func TestLoad_CustomValues(t *testing.T) {
	viper.Reset()

	viper.Set("slo.definitions_dir", "/custom/slos")
	viper.Set("runbook.definitions_dir", "/custom/runbooks")
	viper.Set("runbook.allow_shell", true)
	viper.Set("storage.type", "postgres")
	viper.Set("storage.path", "/tmp/data")
	viper.Set("integrations.prometheus.url", "http://prom:9090")
	viper.Set("integrations.prometheus.timeout", "60s")
	viper.Set("integrations.grafana.url", "http://grafana:3000")
	viper.Set("integrations.grafana.token", "glsa_key123")
	viper.Set("integrations.slack.webhook_url", "https://hooks.slack.com/xxx")
	viper.Set("project.name", "myproject")
	viper.Set("project.team", "sre")
	viper.Set("toil.categories", []string{"alpha", "beta"})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.SLO.DefinitionsDir != "/custom/slos" {
		t.Errorf("SLO.DefinitionsDir = %q", cfg.SLO.DefinitionsDir)
	}
	if cfg.Runbook.DefinitionsDir != "/custom/runbooks" {
		t.Errorf("Runbook.DefinitionsDir = %q", cfg.Runbook.DefinitionsDir)
	}
	if !cfg.Runbook.AllowShell {
		t.Error("Runbook.AllowShell should be true")
	}
	if cfg.Storage.Type != "postgres" {
		t.Errorf("Storage.Type = %q", cfg.Storage.Type)
	}
	if cfg.Storage.Path != "/tmp/data" {
		t.Errorf("Storage.Path = %q", cfg.Storage.Path)
	}
	if cfg.Integrations.Prometheus.URL != "http://prom:9090" {
		t.Errorf("Prometheus.URL = %q", cfg.Integrations.Prometheus.URL)
	}
	if cfg.Integrations.Grafana.URL != "http://grafana:3000" {
		t.Errorf("Grafana.URL = %q", cfg.Integrations.Grafana.URL)
	}
	if cfg.Integrations.Grafana.Token != "glsa_key123" {
		t.Errorf("Grafana.Token = %q", cfg.Integrations.Grafana.Token)
	}
	if cfg.Integrations.Slack.WebhookURL != "https://hooks.slack.com/xxx" {
		t.Errorf("Slack.WebhookURL = %q", cfg.Integrations.Slack.WebhookURL)
	}
	if cfg.Project.Name != "myproject" {
		t.Errorf("Project.Name = %q", cfg.Project.Name)
	}
	if cfg.Project.Team != "sre" {
		t.Errorf("Project.Team = %q", cfg.Project.Team)
	}
	if len(cfg.Toil.Categories) != 2 || cfg.Toil.Categories[0] != "alpha" {
		t.Errorf("Toil.Categories = %v", cfg.Toil.Categories)
	}
}

func TestLoad_PartialConfig_FillsDefaults(t *testing.T) {
	viper.Reset()

	// Set only some fields, others should get defaults
	viper.Set("project.name", "partial")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Project.Name != "partial" {
		t.Errorf("Project.Name = %q", cfg.Project.Name)
	}
	// Defaults should still be applied
	if cfg.SLO.DefinitionsDir != "./slos" {
		t.Errorf("default SLO dir not applied: %q", cfg.SLO.DefinitionsDir)
	}
	if cfg.Storage.Type != "file" {
		t.Errorf("default storage type not applied: %q", cfg.Storage.Type)
	}
}
