package plugin

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

var (
	timeFilterRegex           = regexp.MustCompile(`\$__timeFilter\(\s*([^)]+?)\s*\)`)
	timeFilterIsoRegex        = regexp.MustCompile(`\$__timeFilterIso\(\s*([^)]+?)\s*\)`)
	unixEpochFilterRegex      = regexp.MustCompile(`\$__unixEpochFilter\(\s*([^)]+?)\s*\)`)
	unixEpochMilliFilterRegex = regexp.MustCompile(`\$__unixEpochMilliFilter\(\s*([^)]+?)\s*\)`)
	timeGroupRegex            = regexp.MustCompile(`\$__timeGroup\(\s*([^,)]+?)\s*,\s*([^)]+?)\s*\)`)
	timeFromIsoRegex          = regexp.MustCompile(`\$__timeFromIso(?:\(\))?([^A-Za-z0-9_]|$)`)
	timeToIsoRegex            = regexp.MustCompile(`\$__timeToIso(?:\(\))?([^A-Za-z0-9_]|$)`)
	timeFromRegex             = regexp.MustCompile(`\$__(?:timeFrom|unixEpochFrom)(?:\(\))?([^A-Za-z0-9_]|$)`)
	timeToRegex               = regexp.MustCompile(`\$__(?:timeTo|unixEpochTo)(?:\(\))?([^A-Za-z0-9_]|$)`)
)

// ApplyMacros replaces Grafana macros in a SQL string with SQLite-compatible expressions.
func ApplyMacros(sql string, timeRange backend.TimeRange, intervalMS int64) string {
	fromUnix := timeRange.From.Unix()
	toUnix := timeRange.To.Unix()
	fromMilli := timeRange.From.UnixMilli()
	toMilli := timeRange.To.UnixMilli()
	fromIso := timeRange.From.UTC().Format(time.RFC3339)
	toIso := timeRange.To.UTC().Format(time.RFC3339)

	// $__timeFilterIso(col) → (col >= '<from>' AND col <= '<to>')
	sql = timeFilterIsoRegex.ReplaceAllStringFunc(sql, func(match string) string {
		sub := timeFilterIsoRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		col := strings.TrimSpace(sub[1])
		return fmt.Sprintf("(%s >= '%s' AND %s <= '%s')", col, fromIso, col, toIso)
	})

	// $__timeFilter(col) → (col >= <from> AND col <= <to>)
	sql = timeFilterRegex.ReplaceAllStringFunc(sql, func(match string) string {
		sub := timeFilterRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		col := strings.TrimSpace(sub[1])
		return fmt.Sprintf("(%s >= %d AND %s <= %d)", col, fromUnix, col, toUnix)
	})

	// $__unixEpochMilliFilter(col) → (col >= <fromMilli> AND col <= <toMilli>)
	sql = unixEpochMilliFilterRegex.ReplaceAllStringFunc(sql, func(match string) string {
		sub := unixEpochMilliFilterRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		col := strings.TrimSpace(sub[1])
		return fmt.Sprintf("(%s >= %d AND %s <= %d)", col, fromMilli, col, toMilli)
	})

	// $__unixEpochFilter(col) → (col >= <from> AND col <= <to>)
	sql = unixEpochFilterRegex.ReplaceAllStringFunc(sql, func(match string) string {
		sub := unixEpochFilterRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		col := strings.TrimSpace(sub[1])
		return fmt.Sprintf("(%s >= %d AND %s <= %d)", col, fromUnix, col, toUnix)
	})

	// $__timeGroup(col, interval) → (CAST(col / N AS INTEGER) * N)
	sql = timeGroupRegex.ReplaceAllStringFunc(sql, func(match string) string {
		sub := timeGroupRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		col := strings.TrimSpace(sub[1])
		intervalStr := strings.TrimSpace(sub[2])
		seconds := parseInterval(intervalStr, intervalMS)
		if seconds <= 0 {
			seconds = 60 // default to 1 minute
		}
		return fmt.Sprintf("(CAST(%s / %d AS INTEGER) * %d)", col, seconds, seconds)
	})

	// Replace ISO variants before plain $__timeFrom/$__timeTo
	sql = timeFromIsoRegex.ReplaceAllString(sql, fmt.Sprintf("'%s'$1", fromIso))
	sql = timeToIsoRegex.ReplaceAllString(sql, fmt.Sprintf("'%s'$1", toIso))

	// $__timeFrom / $__timeFrom() / $__unixEpochFrom → unix epoch seconds
	sql = timeFromRegex.ReplaceAllString(sql, strconv.FormatInt(fromUnix, 10)+"$1")

	// $__timeTo / $__timeTo() / $__unixEpochTo → unix epoch seconds
	sql = timeToRegex.ReplaceAllString(sql, strconv.FormatInt(toUnix, 10)+"$1")

	return sql
}

// parseInterval converts an interval string to seconds.
// Supports: "500ms", "1s", "5m", "1h", "1d", "1w", plain integer seconds, "$__interval".
func parseInterval(s string, intervalMS int64) int64 {
	s = strings.TrimSpace(s)

	if s == "$__interval" {
		if intervalMS <= 0 {
			return 0
		}
		if intervalMS < 1000 {
			return 1
		}
		return intervalMS / 1000
	}

	// Try plain integer (seconds)
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}

	// Try Go duration format (ms, s, m, h, etc.)
	if d, err := time.ParseDuration(s); err == nil && d > 0 {
		if d < time.Second {
			return 1
		}
		return int64(d / time.Second)
	}

	// Try custom format with 'd' (days) or 'w' (weeks) suffix
	if strings.HasSuffix(s, "d") {
		if n, err := strconv.ParseInt(strings.TrimSuffix(s, "d"), 10, 64); err == nil {
			return n * 86400
		}
	}
	if strings.HasSuffix(s, "w") {
		if n, err := strconv.ParseInt(strings.TrimSuffix(s, "w"), 10, 64); err == nil {
			return n * 7 * 86400
		}
	}

	return 0
}
