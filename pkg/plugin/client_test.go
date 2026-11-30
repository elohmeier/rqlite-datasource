package plugin

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewRqliteClient_Validation(t *testing.T) {
	if _, err := NewRqliteClient("http://localhost:4001/", PluginSettings{
		ConsistencyLevel: "auto",
		QueryTimeout:     "10s",
		Freshness:        "1s",
		FreshnessStrict:  true,
	}); err != nil {
		t.Fatalf("expected valid settings, got error: %v", err)
	}

	if _, err := NewRqliteClient("http://localhost:4001", PluginSettings{ConsistencyLevel: "invalid"}); err == nil {
		t.Fatal("expected error for invalid consistency level")
	}
	if _, err := NewRqliteClient("http://localhost:4001", PluginSettings{QueryTimeout: "not-a-duration"}); err == nil {
		t.Fatal("expected error for invalid query timeout")
	}
	if _, err := NewRqliteClient("http://localhost:4001", PluginSettings{QueryTimeout: "-5s"}); err == nil {
		t.Fatal("expected error for negative query timeout")
	}
	if _, err := NewRqliteClient("http://localhost:4001", PluginSettings{Freshness: "0s"}); err == nil {
		t.Fatal("expected error for zero freshness")
	}
}

func TestPluginSettings_NumericTimeoutDoesNotConflict(t *testing.T) {
	// Grafana's AdvancedHttpSettings writes a numeric timeout (in seconds) to jsonData.timeout
	raw := []byte(`{"consistencyLevel":"weak","timeout":30,"queryTimeout":"15s"}`)
	var settings PluginSettings
	if err := json.Unmarshal(raw, &settings); err != nil {
		t.Fatalf("failed to unmarshal settings with numeric timeout: %v", err)
	}
	if got := settings.EffectiveQueryTimeout(); got != "15s" {
		t.Fatalf("expected queryTimeout '15s', got %q", got)
	}

	// Legacy string timeout fallback still works when queryTimeout is empty
	legacyRaw := []byte(`{"consistencyLevel":"weak","timeout":"10s"}`)
	var legacy PluginSettings
	if err := json.Unmarshal(legacyRaw, &legacy); err != nil {
		t.Fatalf("failed to unmarshal legacy settings: %v", err)
	}
	if got := legacy.EffectiveQueryTimeout(); got != "10s" {
		t.Fatalf("expected legacy queryTimeout '10s', got %q", got)
	}
}

func TestRqliteClient_Query(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/db/query" {
			t.Errorf("expected /db/query, got %s", r.URL.Path)
		}

		q := r.URL.Query()
		if got := q.Get("level"); got != "auto" {
			t.Errorf("expected level=auto, got %q", got)
		}
		if got := q.Get("db_timeout"); got != "5s" {
			t.Errorf("expected db_timeout=5s, got %q", got)
		}
		if got := q.Get("freshness"); got != "2s" {
			t.Errorf("expected freshness=2s, got %q", got)
		}
		if !q.Has("freshness_strict") {
			t.Errorf("expected freshness_strict query param to be present")
		}

		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		body, _ := io.ReadAll(r.Body)
		var queries []string
		if err := json.Unmarshal(body, &queries); err != nil {
			t.Errorf("failed to unmarshal body: %v", err)
		}
		if len(queries) != 1 || queries[0] != "SELECT 1" {
			t.Errorf("unexpected query: %v", queries)
		}

		// Include a 64-bit integer > 2^53 to verify json.Number preservation
		_, _ = w.Write([]byte(`{"results":[{"columns":["id"],"types":["integer"],"values":[[9007199254740993]]}]}`))
	}))
	defer server.Close()

	client := &RqliteClient{
		httpClient:       server.Client(),
		baseURL:          server.URL,
		consistencyLevel: "auto",
		queryTimeout:     "5s",
		freshness:        "2s",
		freshnessStrict:  true,
	}

	result, err := client.Query(context.Background(), "SELECT 1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(result.Results))
	}
	num, ok := result.Results[0].Values[0][0].(json.Number)
	if !ok {
		t.Fatalf("expected json.Number, got %T", result.Results[0].Values[0][0])
	}
	if num.String() != "9007199254740993" {
		t.Fatalf("expected exact 64-bit integer 9007199254740993, got %s", num.String())
	}
}

func TestRqliteClient_Query_OmitsFreshnessForWeakLevel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Has("freshness") || q.Has("freshness_strict") {
			t.Errorf("freshness params should not be sent for weak consistency: %v", q)
		}
		_ = json.NewEncoder(w).Encode(RqliteQueryResponse{})
	}))
	defer server.Close()

	client := &RqliteClient{
		httpClient:       server.Client(),
		baseURL:          server.URL,
		consistencyLevel: "weak",
		freshness:        "1s",
		freshnessStrict:  true,
	}

	if _, err := client.Query(context.Background(), "SELECT 1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRqliteClient_CheckReady(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/readyz" {
			t.Errorf("expected /readyz, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("[+]ok"))
	}))
	defer server.Close()

	client := &RqliteClient{
		httpClient:       server.Client(),
		baseURL:          server.URL,
		consistencyLevel: "weak",
	}

	err := client.CheckReady(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRqliteClient_CheckReady_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("not ready"))
	}))
	defer server.Close()

	client := &RqliteClient{
		httpClient:       server.Client(),
		baseURL:          server.URL,
		consistencyLevel: "weak",
	}

	err := client.CheckReady(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRqliteClient_Query_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("dial tcp 10.0.0.12:4001: connect: connection refused"))
	}))
	defer server.Close()

	client := &RqliteClient{
		httpClient:       server.Client(),
		baseURL:          server.URL,
		consistencyLevel: "weak",
	}

	_, err := client.Query(context.Background(), "SELECT 1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if strings.Contains(err.Error(), "10.0.0.12") {
		t.Fatalf("backend details leaked in error: %q", err.Error())
	}
	if err.Error() != genericQueryErrorMessage {
		t.Fatalf("expected generic error %q, got %q", genericQueryErrorMessage, err.Error())
	}
}
