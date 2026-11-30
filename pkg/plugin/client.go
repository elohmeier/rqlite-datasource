package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend/httpclient"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

var validConsistencyLevels = map[string]bool{
	"none":         true,
	"weak":         true,
	"linearizable": true,
	"strong":       true,
	"auto":         true,
}

// RqliteClient wraps HTTP communication with a rqlite cluster.
type RqliteClient struct {
	httpClient       *http.Client
	baseURL          string
	consistencyLevel string
	queryTimeout     string
	freshness        string
	freshnessStrict  bool
}

// NewRqliteClient creates a new RqliteClient using Grafana's HTTP client provider.
func NewRqliteClient(baseURL string, settings PluginSettings, opts ...httpclient.Options) (*RqliteClient, error) {
	var httpOpts httpclient.Options
	if len(opts) > 0 {
		httpOpts = opts[0]
	}

	client, err := httpclient.New(httpOpts)
	if err != nil {
		return nil, fmt.Errorf("creating HTTP client: %w", err)
	}

	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")

	consistencyLevel := strings.ToLower(strings.TrimSpace(settings.ConsistencyLevel))
	if consistencyLevel == "" {
		consistencyLevel = "weak"
	}
	if !validConsistencyLevels[consistencyLevel] {
		return nil, fmt.Errorf("invalid consistency level %q", settings.ConsistencyLevel)
	}

	queryTimeout := settings.EffectiveQueryTimeout()
	if queryTimeout != "" {
		d, err := time.ParseDuration(queryTimeout)
		if err != nil || d <= 0 {
			return nil, fmt.Errorf("invalid query timeout %q: must be a positive duration (e.g. 10s)", queryTimeout)
		}
	}

	freshness := strings.TrimSpace(settings.Freshness)
	if freshness != "" {
		d, err := time.ParseDuration(freshness)
		if err != nil || d <= 0 {
			return nil, fmt.Errorf("invalid freshness %q: must be a positive duration (e.g. 1s)", freshness)
		}
	}

	return &RqliteClient{
		httpClient:       client,
		baseURL:          baseURL,
		consistencyLevel: consistencyLevel,
		queryTimeout:     queryTimeout,
		freshness:        freshness,
		freshnessStrict:  settings.FreshnessStrict,
	}, nil
}

func (c *RqliteClient) buildQueryURL() string {
	params := url.Values{}
	level := c.consistencyLevel
	if level == "" {
		level = "weak"
	}
	params.Set("level", level)

	if c.queryTimeout != "" {
		params.Set("db_timeout", c.queryTimeout)
	}
	if c.freshness != "" && (level == "none" || level == "auto") {
		params.Set("freshness", c.freshness)
		if c.freshnessStrict {
			params.Set("freshness_strict", "")
		}
	}

	return fmt.Sprintf("%s/db/query?%s", c.baseURL, params.Encode())
}

// Query executes a SQL query against rqlite and returns the response.
func (c *RqliteClient) Query(ctx context.Context, sql string) (*RqliteQueryResponse, error) {
	body, err := json.Marshal([]string{sql})
	if err != nil {
		return nil, fmt.Errorf("marshaling query: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.buildQueryURL(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing query: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.DefaultLogger.Error("rqlite query returned non-OK status", "status", resp.StatusCode, "body", string(respBody))
		return nil, errors.New(genericQueryErrorMessage)
	}

	var result RqliteQueryResponse
	dec := json.NewDecoder(bytes.NewReader(respBody))
	dec.UseNumber()
	if err := dec.Decode(&result); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	return &result, nil
}

// CheckReady checks if the rqlite node is ready.
func (c *RqliteClient) CheckReady(ctx context.Context) error {
	readyURL := fmt.Sprintf("%s/readyz", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, readyURL, nil)
	if err != nil {
		return fmt.Errorf("creating readiness request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("checking readiness: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("rqlite not ready (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}
