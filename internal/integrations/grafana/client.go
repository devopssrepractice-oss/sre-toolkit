package grafana

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client is a Grafana HTTP API client using service account tokens.
// Grafana API keys are deprecated — use service account tokens instead.
// See: https://grafana.com/docs/grafana/latest/administration/service-accounts/
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewClient creates a new Grafana API client.
// The token should be a service account token (preferred) or a legacy API key.
func NewClient(baseURL, token string) *Client {
	// Sanitize: strip trailing slash for consistent URL building
	baseURL = strings.TrimRight(baseURL, "/")

	return &Client{
		baseURL: baseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Annotation represents a Grafana annotation.
type Annotation struct {
	DashboardID int      `json:"dashboardId,omitempty"`
	PanelID     int      `json:"panelId,omitempty"`
	Time        int64    `json:"time"`
	TimeEnd     int64    `json:"timeEnd,omitempty"`
	Tags        []string `json:"tags"`
	Text        string   `json:"text"`
}

// CreateAnnotation adds an annotation to Grafana.
func (c *Client) CreateAnnotation(ctx context.Context, annotation Annotation) error {
	body, err := json.Marshal(annotation)
	if err != nil {
		return fmt.Errorf("marshaling annotation: %w", err)
	}

	reqURL := c.baseURL + "/api/annotations"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("posting annotation: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Grafana returned status %d", resp.StatusCode)
	}

	return nil
}

// AnnotateIncident creates an annotation for an incident.
func (c *Client) AnnotateIncident(ctx context.Context, incidentID, title string, severity string, startTime time.Time, endTime *time.Time) error {
	annotation := Annotation{
		Time: startTime.UnixMilli(),
		Tags: []string{"incident", severity, incidentID},
		Text: fmt.Sprintf("Incident: %s [%s] (%s)", title, severity, incidentID),
	}

	if endTime != nil {
		annotation.TimeEnd = endTime.UnixMilli()
	}

	return c.CreateAnnotation(ctx, annotation)
}

// AnnotateSLOBreach creates an annotation for an SLO breach.
func (c *Client) AnnotateSLOBreach(ctx context.Context, service, sloName string, burnRate float64) error {
	annotation := Annotation{
		Time: time.Now().UnixMilli(),
		Tags: []string{"slo-breach", service, sloName},
		Text: fmt.Sprintf("SLO Breach: %s/%s — Burn rate: %.1fx", service, sloName, burnRate),
	}

	return c.CreateAnnotation(ctx, annotation)
}

// HealthCheck verifies Grafana connectivity.
func (c *Client) HealthCheck(ctx context.Context) error {
	reqURL := c.baseURL + "/api/health"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("connecting to Grafana at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Grafana unhealthy: status %d", resp.StatusCode)
	}
	return nil
}
