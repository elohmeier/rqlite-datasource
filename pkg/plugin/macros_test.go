package plugin

import (
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

func TestApplyMacros_TimeFilter(t *testing.T) {
	tr := backend.TimeRange{
		From: time.Unix(1000, 0).UTC(),
		To:   time.Unix(2000, 0).UTC(),
	}

	tests := []struct {
		name     string
		sql      string
		expected string
	}{
		{
			name:     "simple column",
			sql:      "SELECT * FROM t WHERE $__timeFilter(ts)",
			expected: "SELECT * FROM t WHERE (ts >= 1000 AND ts <= 2000)",
		},
		{
			name:     "qualified and quoted column with spaces",
			sql:      `SELECT * FROM metrics m WHERE a = 1 OR $__timeFilter( m."created-at" )`,
			expected: `SELECT * FROM metrics m WHERE a = 1 OR (m."created-at" >= 1000 AND m."created-at" <= 2000)`,
		},
		{
			name:     "unixEpochFilter",
			sql:      "SELECT * FROM t WHERE $__unixEpochFilter(created_at)",
			expected: "SELECT * FROM t WHERE (created_at >= 1000 AND created_at <= 2000)",
		},
		{
			name:     "unixEpochMilliFilter",
			sql:      "SELECT * FROM t WHERE $__unixEpochMilliFilter(ts_ms)",
			expected: "SELECT * FROM t WHERE (ts_ms >= 1000000 AND ts_ms <= 2000000)",
		},
		{
			name:     "timeFilterIso",
			sql:      "SELECT * FROM t WHERE $__timeFilterIso(m.ts)",
			expected: "SELECT * FROM t WHERE (m.ts >= '1970-01-01T00:16:40Z' AND m.ts <= '1970-01-01T00:33:20Z')",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyMacros(tt.sql, tr, 60000)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestApplyMacros_TimeFromTo(t *testing.T) {
	tr := backend.TimeRange{
		From: time.Unix(1000, 0).UTC(),
		To:   time.Unix(2000, 0).UTC(),
	}

	tests := []struct {
		name     string
		sql      string
		expected string
	}{
		{
			name:     "plain macros",
			sql:      "SELECT * FROM t WHERE ts BETWEEN $__timeFrom AND $__timeTo",
			expected: "SELECT * FROM t WHERE ts BETWEEN 1000 AND 2000",
		},
		{
			name:     "with parens and unix aliases",
			sql:      "SELECT * FROM t WHERE ts >= $__timeFrom() AND ts <= $__timeTo() OR ts >= $__unixEpochFrom() AND ts <= $__unixEpochTo()",
			expected: "SELECT * FROM t WHERE ts >= 1000 AND ts <= 2000 OR ts >= 1000 AND ts <= 2000",
		},
		{
			name:     "ISO macros do not collide with plain macros",
			sql:      "SELECT * FROM t WHERE ts >= $__timeFromIso() AND ts <= $__timeToIso",
			expected: "SELECT * FROM t WHERE ts >= '1970-01-01T00:16:40Z' AND ts <= '1970-01-01T00:33:20Z'",
		},
		{
			name:     "does not partially match unknown longer macro name",
			sql:      "SELECT $__timeFromCustom FROM t",
			expected: "SELECT $__timeFromCustom FROM t",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyMacros(tt.sql, tr, 60000)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestApplyMacros_TimeGroup(t *testing.T) {
	tr := backend.TimeRange{
		From: time.Unix(1000, 0).UTC(),
		To:   time.Unix(2000, 0).UTC(),
	}

	tests := []struct {
		name       string
		sql        string
		intervalMS int64
		expected   string
	}{
		{
			name:       "5 minutes",
			sql:        "SELECT $__timeGroup(ts, 5m), COUNT(*) FROM t GROUP BY 1",
			intervalMS: 60000,
			expected:   "SELECT (CAST(ts / 300 AS INTEGER) * 300), COUNT(*) FROM t GROUP BY 1",
		},
		{
			name:       "qualified column",
			sql:        `SELECT $__timeGroup(m."ts", 1h), COUNT(*) FROM t m GROUP BY 1`,
			intervalMS: 60000,
			expected:   `SELECT (CAST(m."ts" / 3600 AS INTEGER) * 3600), COUNT(*) FROM t m GROUP BY 1`,
		},
		{
			name:       "1 day",
			sql:        "SELECT $__timeGroup(ts, 1d), COUNT(*) FROM t GROUP BY 1",
			intervalMS: 60000,
			expected:   "SELECT (CAST(ts / 86400 AS INTEGER) * 86400), COUNT(*) FROM t GROUP BY 1",
		},
		{
			name:       "1 week",
			sql:        "SELECT $__timeGroup(ts, 1w), COUNT(*) FROM t GROUP BY 1",
			intervalMS: 60000,
			expected:   "SELECT (CAST(ts / 604800 AS INTEGER) * 604800), COUNT(*) FROM t GROUP BY 1",
		},
		{
			name:       "plain seconds",
			sql:        "SELECT $__timeGroup(ts, 60), COUNT(*) FROM t GROUP BY 1",
			intervalMS: 60000,
			expected:   "SELECT (CAST(ts / 60 AS INTEGER) * 60), COUNT(*) FROM t GROUP BY 1",
		},
		{
			name:       "$__interval",
			sql:        "SELECT $__timeGroup(ts, $__interval), COUNT(*) FROM t GROUP BY 1",
			intervalMS: 60000,
			expected:   "SELECT (CAST(ts / 60 AS INTEGER) * 60), COUNT(*) FROM t GROUP BY 1",
		},
		{
			name:       "sub-second $__interval clamps to 1s",
			sql:        "SELECT $__timeGroup(ts, $__interval) FROM t",
			intervalMS: 500,
			expected:   "SELECT (CAST(ts / 1 AS INTEGER) * 1) FROM t",
		},
		{
			name:       "sub-second literal duration clamps to 1s",
			sql:        "SELECT $__timeGroup(ts, 500ms) FROM t",
			intervalMS: 60000,
			expected:   "SELECT (CAST(ts / 1 AS INTEGER) * 1) FROM t",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyMacros(tt.sql, tr, tt.intervalMS)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestApplyMacros_MultipleMacros(t *testing.T) {
	tr := backend.TimeRange{
		From: time.Unix(1000, 0).UTC(),
		To:   time.Unix(2000, 0).UTC(),
	}

	sql := "SELECT $__timeGroup(ts, 5m) as time, value FROM t WHERE $__timeFilter(ts) GROUP BY 1"
	result := ApplyMacros(sql, tr, 60000)
	expected := "SELECT (CAST(ts / 300 AS INTEGER) * 300) as time, value FROM t WHERE (ts >= 1000 AND ts <= 2000) GROUP BY 1"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestApplyMacros_NoMacros(t *testing.T) {
	tr := backend.TimeRange{
		From: time.Unix(1000, 0).UTC(),
		To:   time.Unix(2000, 0).UTC(),
	}

	sql := "SELECT * FROM users"
	result := ApplyMacros(sql, tr, 60000)
	if result != sql {
		t.Errorf("expected %q, got %q", sql, result)
	}
}
