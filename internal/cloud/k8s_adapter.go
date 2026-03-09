package cloud

import (
	"context"

	"github.com/devopssrepractice/sre-toolkit/internal/cloud/kubernetes"
	"github.com/devopssrepractice/sre-toolkit/internal/config"
)

// k8sAdapter wraps the Kubernetes client to implement Provider.
type k8sAdapter struct {
	client *kubernetes.Client
}

func newKubernetesProvider(cfg config.KubernetesConfig) (*k8sAdapter, error) {
	client, err := kubernetes.NewClient(cfg.Kubeconfig, cfg.Context)
	if err != nil {
		return nil, err
	}
	return &k8sAdapter{client: client}, nil
}

func (k *k8sAdapter) Name() string { return "kubernetes" }

func (k *k8sAdapter) CheckQuotas(ctx context.Context) ([]QuotaResult, error) {
	results, err := k.client.CheckQuotas(ctx)
	if err != nil {
		return nil, err
	}
	return convertK8sResults(results), nil
}

func (k *k8sAdapter) CheckService(ctx context.Context, namespace string) ([]QuotaResult, error) {
	results, err := k.client.CheckNamespace(ctx, namespace)
	if err != nil {
		return nil, err
	}
	return convertK8sResults(results), nil
}

func (k *k8sAdapter) ListServices() []string {
	return []string{"resourcequotas", "limitranges"}
}

func convertK8sResults(k8sResults []kubernetes.QuotaResult) []QuotaResult {
	results := make([]QuotaResult, len(k8sResults))
	for i, r := range k8sResults {
		results[i] = QuotaResult{
			Provider:    "kubernetes",
			Service:     r.Namespace,
			QuotaName:   r.Resource,
			Value:       r.Hard,
			Usage:       r.Used,
			UsagePct:    r.UsagePct,
			Region:      r.Namespace,
			UsageSource: "kubectl",
		}
	}
	return results
}
