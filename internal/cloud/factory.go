package cloud

import (
	"context"
	"fmt"

	"github.com/devopssrepractice/sre-toolkit/internal/config"
)

// NewProvider creates a cloud provider by name using the given configuration.
func NewProvider(ctx context.Context, name string, cfg config.CloudConfig) (Provider, error) {
	switch name {
	case "aws":
		return newAWSAdapter(ctx, cfg.AWS)
	case "azure":
		return newAzureProvider(cfg.Azure)
	case "gcp":
		return newGCPProvider(cfg.GCP)
	case "kubernetes", "k8s":
		return newKubernetesProvider(cfg.Kubernetes)
	default:
		return nil, fmt.Errorf("unsupported cloud provider: %q (supported: aws, azure, gcp, kubernetes)", name)
	}
}

// AvailableProviders returns the list of supported provider names.
func AvailableProviders() []string {
	return []string{"aws", "azure", "gcp", "kubernetes"}
}
