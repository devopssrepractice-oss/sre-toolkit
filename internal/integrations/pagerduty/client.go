package pagerduty

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const eventsAPIV2URL = "https://events.pagerduty.com/v2/enqueue"
const restAPIBaseURL = "https://api.pagerduty.com"

// Client is a PagerDuty Events API v2 client.
type Client struct {
	routingKey string
	apiToken   string // REST API token for read operations (oncall, schedules)
	httpClient *http.Client
}

// NewClient creates a new PagerDuty client with the given routing (integration) key.
func NewClient(routingKey string) *Client {
	return &Client{
		routingKey: routingKey,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// WithAPIToken sets the REST API token for read operations like on-call queries.
func (c *Client) WithAPIToken(token string) *Client {
	c.apiToken = token
	return c
}

// Severity represents PagerDuty event severity levels.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityError    Severity = "error"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

// Event represents an Events API v2 payload.
type Event struct {
	RoutingKey  string       `json:"routing_key"`
	EventAction string       `json:"event_action"` // trigger, acknowledge, resolve
	DedupKey    string       `json:"dedup_key,omitempty"`
	Payload     EventPayload `json:"payload"`
}

// EventPayload is the payload section of a PagerDuty event.
type EventPayload struct {
	Summary   string            `json:"summary"`
	Source    string            `json:"source"`
	Severity  string            `json:"severity"` // critical, error, warning, info
	Component string            `json:"component,omitempty"`
	Group     string            `json:"group,omitempty"`
	Class     string            `json:"class,omitempty"`
	CustomDetails map[string]interface{} `json:"custom_details,omitempty"`
	Timestamp string            `json:"timestamp,omitempty"`
}

// EventResponse is the response from the PagerDuty Events API.
type EventResponse struct {
	Status   string `json:"status"`
	Message  string `json:"message"`
	DedupKey string `json:"dedup_key"`
}

// Trigger sends a trigger event to PagerDuty.
func (c *Client) Trigger(ctx context.Context, summary, source string, severity Severity, dedupKey string, details map[string]interface{}) (*EventResponse, error) {
	event := Event{
		RoutingKey:  c.routingKey,
		EventAction: "trigger",
		DedupKey:    dedupKey,
		Payload: EventPayload{
			Summary:       summary,
			Source:        source,
			Severity:      string(severity),
			Timestamp:     time.Now().UTC().Format(time.RFC3339),
			CustomDetails: details,
		},
	}
	return c.sendEvent(ctx, event)
}

// Acknowledge sends an acknowledge event.
func (c *Client) Acknowledge(ctx context.Context, dedupKey string) (*EventResponse, error) {
	event := Event{
		RoutingKey:  c.routingKey,
		EventAction: "acknowledge",
		DedupKey:    dedupKey,
	}
	return c.sendEvent(ctx, event)
}

// Resolve sends a resolve event.
func (c *Client) Resolve(ctx context.Context, dedupKey string) (*EventResponse, error) {
	event := Event{
		RoutingKey:  c.routingKey,
		EventAction: "resolve",
		DedupKey:    dedupKey,
	}
	return c.sendEvent(ctx, event)
}

func (c *Client) sendEvent(ctx context.Context, event Event) (*EventResponse, error) {
	body, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("marshaling event: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, eventsAPIV2URL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending event: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PagerDuty returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var eventResp EventResponse
	if err := json.Unmarshal(respBody, &eventResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	return &eventResp, nil
}

// OnCall represents a PagerDuty on-call entry.
type OnCall struct {
	User             OnCallUser   `json:"user"`
	Schedule         OnCallRef    `json:"schedule"`
	EscalationPolicy OnCallRef    `json:"escalation_policy"`
	EscalationLevel  int          `json:"escalation_level"`
	Start            string       `json:"start"`
	End              string       `json:"end"`
}

// OnCallUser represents a PagerDuty user in an on-call entry.
type OnCallUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// OnCallRef represents a named PagerDuty resource reference.
type OnCallRef struct {
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

type onCallsResponse struct {
	OnCalls []OnCall `json:"oncalls"`
}

// GetOnCalls returns the current on-call entries from PagerDuty REST API.
// Requires an API token set via WithAPIToken().
func (c *Client) GetOnCalls(ctx context.Context) ([]OnCall, error) {
	if c.apiToken == "" {
		return nil, fmt.Errorf("PagerDuty API token required for on-call queries (set integrations.pagerduty.api_token)")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, restAPIBaseURL+"/oncalls?earliest=true", nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Token token="+c.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("querying on-calls: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PagerDuty returned status %d: %s", resp.StatusCode, string(body))
	}

	var result onCallsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing on-calls response: %w", err)
	}

	return result.OnCalls, nil
}
