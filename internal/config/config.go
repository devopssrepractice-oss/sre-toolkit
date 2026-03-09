package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config represents the full SRE Toolkit configuration.
type Config struct {
	Project       ProjectConfig       `mapstructure:"project"`
	SLO           SLOConfig           `mapstructure:"slo"`
	Runbook       RunbookConfig       `mapstructure:"runbook"`
	Integrations  IntegrationsConfig  `mapstructure:"integrations"`
	Cloud         CloudConfig         `mapstructure:"cloud"`
	Storage       StorageConfig       `mapstructure:"storage"`
	Toil          ToilConfig          `mapstructure:"toil"`
	Notifications NotificationsConfig `mapstructure:"notifications"`
	RBAC          RBACConfig          `mapstructure:"rbac"`
}

type ProjectConfig struct {
	Name string `mapstructure:"name"`
	Team string `mapstructure:"team"`
}

type SLOConfig struct {
	DefinitionsDir string `mapstructure:"definitions_dir"`
}

type RunbookConfig struct {
	DefinitionsDir string `mapstructure:"definitions_dir"`
	AllowShell     bool   `mapstructure:"allow_shell"`
}

type IntegrationsConfig struct {
	Prometheus PrometheusConfig `mapstructure:"prometheus"`
	Grafana    GrafanaConfig    `mapstructure:"grafana"`
	Slack      SlackConfig      `mapstructure:"slack"`
}

type PrometheusConfig struct {
	URL      string        `mapstructure:"url"`
	Timeout  time.Duration `mapstructure:"timeout"`
	Username string        `mapstructure:"username"`
	Password string        `mapstructure:"password"`
	Token    string        `mapstructure:"token"`
}

type GrafanaConfig struct {
	URL   string `mapstructure:"url"`
	Token string `mapstructure:"token"`
	// Deprecated: Use Token instead. Kept for backward compatibility.
	APIKey string `mapstructure:"api_key"`
}

type SlackConfig struct {
	WebhookURL     string `mapstructure:"webhook_url"`
	DefaultChannel string `mapstructure:"default_channel"`
}

type CloudConfig struct {
	AWS        AWSConfig        `mapstructure:"aws"`
	Azure      AzureConfig      `mapstructure:"azure"`
	GCP        GCPConfig        `mapstructure:"gcp"`
	Kubernetes KubernetesConfig `mapstructure:"kubernetes"`
}

type AWSConfig struct {
	Region  string `mapstructure:"region"`
	Profile string `mapstructure:"profile"`
}

type AzureConfig struct {
	SubscriptionID string `mapstructure:"subscription_id"`
	TenantID       string `mapstructure:"tenant_id"`
}

type GCPConfig struct {
	Project string `mapstructure:"project"`
	Region  string `mapstructure:"region"`
}

type KubernetesConfig struct {
	Kubeconfig string `mapstructure:"kubeconfig"`
	Context    string `mapstructure:"context"`
}

type StorageConfig struct {
	Type     string         `mapstructure:"type"`
	Path     string         `mapstructure:"path"`
	Postgres PostgresConfig `mapstructure:"postgres"`
}

type PostgresConfig struct {
	DSN            string `mapstructure:"dsn"`
	MaxConnections int    `mapstructure:"max_connections"`
}

type NotificationsConfig struct {
	Webhooks []WebhookConfig `mapstructure:"webhooks"`
}

type WebhookConfig struct {
	Name    string            `mapstructure:"name"`
	URL     string            `mapstructure:"url"`
	Headers map[string]string `mapstructure:"headers"`
	Events  []string          `mapstructure:"events"`
}

type RBACConfig struct {
	Enabled    bool         `mapstructure:"enabled"`
	PolicyFile string       `mapstructure:"policy_file"`
	Roles      []RoleConfig `mapstructure:"roles"`
}

type RoleConfig struct {
	Name        string   `mapstructure:"name"`
	Permissions []string `mapstructure:"permissions"`
}

type ToilConfig struct {
	Categories []string `mapstructure:"categories"`
}

// Load reads the configuration from viper.
func Load() (*Config, error) {
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Apply defaults
	if cfg.SLO.DefinitionsDir == "" {
		cfg.SLO.DefinitionsDir = "./slos"
	}
	if cfg.Runbook.DefinitionsDir == "" {
		cfg.Runbook.DefinitionsDir = "./runbooks"
	}
	if cfg.Storage.Type == "" {
		cfg.Storage.Type = "file"
	}
	if cfg.Storage.Path == "" {
		cfg.Storage.Path = "~/.sre-toolkit/data"
	}
	if cfg.Integrations.Prometheus.Timeout == 0 {
		cfg.Integrations.Prometheus.Timeout = 30 * time.Second
	}
	if len(cfg.Toil.Categories) == 0 {
		cfg.Toil.Categories = []string{
			"deployment", "monitoring", "capacity",
			"access-management", "incident-response",
			"config-changes", "on-call",
		}
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Validate checks configuration values for security issues.
func (c *Config) Validate() error {
	// Validate Prometheus URL
	if c.Integrations.Prometheus.URL != "" {
		if err := validateServiceURL(c.Integrations.Prometheus.URL, "prometheus"); err != nil {
			return err
		}
	}

	// Validate Grafana URL
	if c.Integrations.Grafana.URL != "" {
		if err := validateServiceURL(c.Integrations.Grafana.URL, "grafana"); err != nil {
			return err
		}
	}

	// Validate Slack webhook URL
	if c.Integrations.Slack.WebhookURL != "" {
		wh := c.Integrations.Slack.WebhookURL
		if !strings.HasPrefix(wh, "${") { // skip env var references
			if !strings.HasPrefix(wh, "https://hooks.slack.com/") {
				return fmt.Errorf("invalid slack webhook URL: must start with https://hooks.slack.com/")
			}
		}
	}

	// Cap Prometheus timeout to prevent resource exhaustion
	const maxTimeout = 5 * time.Minute
	if c.Integrations.Prometheus.Timeout > maxTimeout {
		return fmt.Errorf("prometheus timeout %s exceeds maximum %s", c.Integrations.Prometheus.Timeout, maxTimeout)
	}

	return nil
}

// validateServiceURL checks that a URL uses http or https and is well-formed.
func validateServiceURL(rawURL, service string) error {
	if strings.HasPrefix(rawURL, "${") {
		return nil // env var reference, validated at runtime
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid %s URL: %w", service, err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("invalid %s URL scheme %q: must be http or https", service, parsed.Scheme)
	}
	if parsed.Host == "" {
		return fmt.Errorf("invalid %s URL: missing host", service)
	}
	return nil
}
