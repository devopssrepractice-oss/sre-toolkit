package prometheus

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is a Prometheus HTTP API client.
type Client struct {
	baseURL    string
	httpClient *http.Client
	username   string
	password   string
	token      string
}

// NewClient creates a new Prometheus client.
// The baseURL must use http or https scheme.
func NewClient(baseURL string, timeout time.Duration) *Client {
	// Sanitize: strip trailing slash for consistent URL building
	baseURL = strings.TrimRight(baseURL, "/")

	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// WithBasicAuth configures basic authentication.
func (c *Client) WithBasicAuth(username, password string) *Client {
	c.username = username
	c.password = password
	return c
}

// WithBearerToken configures bearer token authentication.
func (c *Client) WithBearerToken(token string) *Client {
	c.token = token
	return c
}

// QueryResponse is the Prometheus API response structure.
type QueryResponse struct {
	Status string     `json:"status"`
	Data   QueryData  `json:"data"`
	Error  string     `json:"error,omitempty"`
}

// QueryData holds the result data.
type QueryData struct {
	ResultType string        `json:"resultType"`
	Result     []QueryResult `json:"result"`
}

// QueryResult is a single result from a Prometheus query.
type QueryResult struct {
	Metric map[string]string `json:"metric"`
	Value  []interface{}     `json:"value"`  // [timestamp, value]
	Values [][]interface{}   `json:"values"` // for range queries
}

// Query executes an instant PromQL query.
func (c *Client) Query(ctx context.Context, query string) (*QueryResponse, error) {
	params := url.Values{}
	params.Set("query", query)

	return c.doQuery(ctx, "/api/v1/query", params)
}

// QueryRange executes a range PromQL query.
func (c *Client) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) (*QueryResponse, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("start", start.Format(time.RFC3339))
	params.Set("end", end.Format(time.RFC3339))
	params.Set("step", step.String())

	return c.doQuery(ctx, "/api/v1/query_range", params)
}

// HealthCheck verifies Prometheus connectivity.
func (c *Client) HealthCheck(ctx context.Context) error {
	reqURL := c.baseURL + "/-/healthy"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("connecting to Prometheus at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Prometheus unhealthy: status %d", resp.StatusCode)
	}
	return nil
}

// QueryScalar executes a query and returns the scalar result.
func (c *Client) QueryScalar(ctx context.Context, query string) (float64, error) {
	resp, err := c.Query(ctx, query)
	if err != nil {
		return 0, err
	}

	if resp.Status != "success" {
		return 0, fmt.Errorf("query failed: %s", resp.Error)
	}

	if len(resp.Data.Result) == 0 {
		return 0, fmt.Errorf("no data returned for query")
	}

	result := resp.Data.Result[0]
	if len(result.Value) < 2 {
		return 0, fmt.Errorf("unexpected result format")
	}

	valueStr, ok := result.Value[1].(string)
	if !ok {
		return 0, fmt.Errorf("unexpected value type")
	}

	var value float64
	if _, err := fmt.Sscanf(valueStr, "%f", &value); err != nil {
		return 0, fmt.Errorf("parsing value: %w", err)
	}

	return value, nil
}

func (c *Client) doQuery(ctx context.Context, path string, params url.Values) (*QueryResponse, error) {
	reqURL := fmt.Sprintf("%s%s?%s", c.baseURL, path, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	c.applyAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing query: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Prometheus returned status %d: %s", resp.StatusCode, string(body))
	}

	var queryResp QueryResponse
	if err := json.Unmarshal(body, &queryResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	return &queryResp, nil
}

func (c *Client) applyAuth(req *http.Request) {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	} else if c.username != "" {
		req.SetBasicAuth(c.username, c.password)
	}
}
