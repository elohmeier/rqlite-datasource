package plugin

import (
	"encoding/json"
	"strings"
)

// PluginSettings holds the datasource configuration.
type PluginSettings struct {
	ConsistencyLevel string `json:"consistencyLevel"`
	QueryTimeout     string `json:"queryTimeout"`
	Freshness        string `json:"freshness"`
	FreshnessStrict  bool   `json:"freshnessStrict"`

	// LegacyTimeout accepts string values from older configs where "timeout"
	// was used for rqlite query timeout, without failing when Grafana's
	// AdvancedHttpSettings writes a numeric HTTP timeout to "timeout".
	LegacyTimeout json.RawMessage `json:"timeout"`
}

// EffectiveQueryTimeout returns the configured rqlite db_timeout duration string,
// falling back to a legacy string-typed "timeout" field if present.
func (s PluginSettings) EffectiveQueryTimeout() string {
	if qt := strings.TrimSpace(s.QueryTimeout); qt != "" {
		return qt
	}
	if len(s.LegacyTimeout) > 0 {
		var legacy string
		if err := json.Unmarshal(s.LegacyTimeout, &legacy); err == nil {
			return strings.TrimSpace(legacy)
		}
	}
	return ""
}

// QueryModel represents a query from the frontend.
type QueryModel struct {
	RawSQL      string   `json:"rawSql"`
	Format      string   `json:"format"` // "table" or "time_series"
	TimeColumns []string `json:"timeColumns"`
}

// RqliteQueryResponse is the response from rqlite's /db/query endpoint.
type RqliteQueryResponse struct {
	Results []RqliteResult `json:"results"`
	Error   string         `json:"error,omitempty"`
}

// RqliteErrorV2 represents the structured error format introduced in rqlite v10.6.0.
type RqliteErrorV2 struct {
	Message string `json:"message"`
}

// RqliteResult is a single result set from rqlite.
type RqliteResult struct {
	Columns []string        `json:"columns"`
	Types   []string        `json:"types"`
	Values  [][]interface{} `json:"values"`
	Error   string          `json:"error,omitempty"`
	ErrorV2 *RqliteErrorV2  `json:"error_v2,omitempty"`
}

// ErrorMessage returns the statement error message from either error_v2 or the legacy error field.
func (r *RqliteResult) ErrorMessage() string {
	if r.ErrorV2 != nil && r.ErrorV2.Message != "" {
		return r.ErrorV2.Message
	}
	return r.Error
}
