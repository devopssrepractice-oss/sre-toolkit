package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// QuotaResult holds Kubernetes resource quota information.
type QuotaResult struct {
	Namespace string
	Resource  string
	Hard      float64
	Used      float64
	UsagePct  float64
}

// Client provides methods to check Kubernetes resource quotas.
type Client struct {
	kubeconfig string
	context    string
}

// NewClient creates a new Kubernetes quota client.
func NewClient(kubeconfig, kubeContext string) (*Client, error) {
	if kubeconfig == "" {
		home, err := os.UserHomeDir()
		if err == nil {
			kubeconfig = filepath.Join(home, ".kube", "config")
		}
	}

	return &Client{
		kubeconfig: kubeconfig,
		context:    kubeContext,
	}, nil
}

// CheckQuotas retrieves resource quotas across all namespaces.
func (c *Client) CheckQuotas(ctx context.Context) ([]QuotaResult, error) {
	args := c.kubectlArgs("get", "resourcequotas", "--all-namespaces", "-o", "json")

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "kubectl", args...) // #nosec G204 -- args built from validated config
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("kubectl get resourcequotas: %w", err)
	}

	return parseResourceQuotas(out)
}

// CheckNamespace retrieves resource quotas for a specific namespace.
func (c *Client) CheckNamespace(ctx context.Context, namespace string) ([]QuotaResult, error) {
	args := c.kubectlArgs("get", "resourcequotas", "-n", namespace, "-o", "json")

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "kubectl", args...) // #nosec G204 -- args built from validated config
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("kubectl get resourcequotas -n %s: %w", namespace, err)
	}

	return parseResourceQuotas(out)
}

// ListNamespaces returns all namespaces in the cluster.
func (c *Client) ListNamespaces(ctx context.Context) ([]string, error) {
	args := c.kubectlArgs("get", "namespaces", "-o", "jsonpath={.items[*].metadata.name}")

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "kubectl", args...) // #nosec G204 -- args built from validated config
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("kubectl get namespaces: %w", err)
	}

	names := strings.Fields(string(out))
	return names, nil
}

func (c *Client) kubectlArgs(args ...string) []string {
	var fullArgs []string
	if c.kubeconfig != "" {
		fullArgs = append(fullArgs, "--kubeconfig", c.kubeconfig)
	}
	if c.context != "" {
		fullArgs = append(fullArgs, "--context", c.context)
	}
	return append(fullArgs, args...)
}

type quotaList struct {
	Items []quotaItem `json:"items"`
}

type quotaItem struct {
	Metadata struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	} `json:"metadata"`
	Status struct {
		Hard map[string]string `json:"hard"`
		Used map[string]string `json:"used"`
	} `json:"status"`
}

func parseResourceQuotas(data []byte) ([]QuotaResult, error) {
	var list quotaList
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("parsing resource quotas: %w", err)
	}

	var results []QuotaResult
	for _, item := range list.Items {
		for resource, hardStr := range item.Status.Hard {
			hard := parseQuantity(hardStr)
			used := parseQuantity(item.Status.Used[resource])

			pct := float64(-1)
			if hard > 0 {
				pct = (used / hard) * 100
			}

			results = append(results, QuotaResult{
				Namespace: item.Metadata.Namespace,
				Resource:  resource,
				Hard:      hard,
				Used:      used,
				UsagePct:  pct,
			})
		}
	}

	return results, nil
}

// parseQuantity converts Kubernetes quantity strings to float64.
func parseQuantity(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	// Handle suffixes: Ki, Mi, Gi, Ti, m (millicores), k, M, G
	multipliers := map[string]float64{
		"Ki": 1024,
		"Mi": 1024 * 1024,
		"Gi": 1024 * 1024 * 1024,
		"Ti": 1024 * 1024 * 1024 * 1024,
		"k":  1000,
		"M":  1000 * 1000,
		"G":  1000 * 1000 * 1000,
	}

	for suffix, mult := range multipliers {
		if strings.HasSuffix(s, suffix) {
			val, err := strconv.ParseFloat(strings.TrimSuffix(s, suffix), 64)
			if err != nil {
				return 0
			}
			return val * mult
		}
	}

	// Handle millicores (e.g., "500m" = 0.5 cores)
	if strings.HasSuffix(s, "m") {
		val, err := strconv.ParseFloat(strings.TrimSuffix(s, "m"), 64)
		if err != nil {
			return 0
		}
		return val / 1000
	}

	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return val
}
