package plugin

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

var timeLayouts = []string{
	time.RFC3339,
	time.RFC3339Nano,
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
	"2006-01-02",
}

// ResultToFrame converts a rqlite result to a Grafana data frame.
func ResultToFrame(result *RqliteResult, timeColumns []string) (*data.Frame, error) {
	if errMsg := result.ErrorMessage(); errMsg != "" {
		return nil, fmt.Errorf("rqlite query error: %s", errMsg)
	}

	frame := data.NewFrame("response")

	timeColSet := make(map[string]bool, len(timeColumns))
	for _, tc := range timeColumns {
		if trimmed := strings.TrimSpace(tc); trimmed != "" {
			timeColSet[strings.ToLower(trimmed)] = true
		}
	}

	// Build fields based on column types (falling back to value inspection when type is empty)
	fields := make([]*data.Field, len(result.Columns))
	isTimeCol := make([]bool, len(result.Columns))
	for i, col := range result.Columns {
		colType := ""
		if i < len(result.Types) {
			colType = strings.ToLower(strings.TrimSpace(result.Types[i]))
		}

		if timeColSet[strings.ToLower(col)] {
			isTimeCol[i] = true
			fields[i] = data.NewField(col, nil, make([]*time.Time, 0, len(result.Values)))
		} else if colType != "" {
			fields[i] = newFieldForType(col, colType, len(result.Values))
		} else {
			fields[i] = inferFieldForColumn(col, result.Values, i)
		}
	}

	// Fill in values
	for _, row := range result.Values {
		for colIdx, field := range fields {
			var val interface{}
			if colIdx < len(row) {
				val = row[colIdx]
			}
			appendValue(field, val, isTimeCol[colIdx])
		}
	}

	frame.Fields = fields
	return frame, nil
}

func newFieldForType(name, colType string, capacity int) *data.Field {
	switch {
	case strings.Contains(colType, "bool"):
		return data.NewField(name, nil, make([]*bool, 0, capacity))
	case strings.Contains(colType, "int"):
		return data.NewField(name, nil, make([]*int64, 0, capacity))
	case strings.Contains(colType, "real") ||
		strings.Contains(colType, "float") ||
		strings.Contains(colType, "double") ||
		strings.Contains(colType, "numeric") ||
		strings.Contains(colType, "decimal"):
		return data.NewField(name, nil, make([]*float64, 0, capacity))
	case strings.Contains(colType, "blob"):
		return data.NewField(name, nil, make([]*string, 0, capacity))
	default:
		// text, varchar, and anything else → string
		return data.NewField(name, nil, make([]*string, 0, capacity))
	}
}

func inferFieldForColumn(name string, rows [][]interface{}, colIdx int) *data.Field {
	capacity := len(rows)
	hasNonNil := false
	allBool := true
	allInt := true
	allFloat := true

	for _, row := range rows {
		if colIdx >= len(row) || row[colIdx] == nil {
			continue
		}
		hasNonNil = true
		switch v := row[colIdx].(type) {
		case bool:
			allInt = false
			allFloat = false
		case int64:
			allBool = false
		case int:
			allBool = false
		case float64:
			allBool = false
			allInt = false
		case json.Number:
			allBool = false
			if _, err := v.Int64(); err != nil {
				allInt = false
				if _, fErr := v.Float64(); fErr != nil {
					allFloat = false
				}
			}
		default:
			allBool = false
			allInt = false
			allFloat = false
		}
	}

	if !hasNonNil {
		return data.NewField(name, nil, make([]*string, 0, capacity))
	}
	if allBool {
		return data.NewField(name, nil, make([]*bool, 0, capacity))
	}
	if allInt {
		return data.NewField(name, nil, make([]*int64, 0, capacity))
	}
	if allFloat {
		return data.NewField(name, nil, make([]*float64, 0, capacity))
	}
	return data.NewField(name, nil, make([]*string, 0, capacity))
}

func appendValue(field *data.Field, val interface{}, isTimeCol bool) {
	if isTimeCol {
		appendTimeValue(field, val)
		return
	}

	if val == nil {
		appendNilValue(field)
		return
	}

	switch field.Type() {
	case data.FieldTypeNullableBool:
		if v, ok := toBool(val); ok {
			field.Append(&v)
		} else {
			field.Append((*bool)(nil))
		}
	case data.FieldTypeNullableInt64:
		if v, ok := toInt64(val); ok {
			field.Append(&v)
		} else {
			field.Append((*int64)(nil))
		}
	case data.FieldTypeNullableFloat64:
		if v, ok := toFloat64(val); ok {
			field.Append(&v)
		} else {
			field.Append((*float64)(nil))
		}
	case data.FieldTypeNullableString:
		v := toString(val)
		field.Append(&v)
	default:
		v := toString(val)
		field.Append(&v)
	}
}

func appendNilValue(field *data.Field) {
	switch field.Type() {
	case data.FieldTypeNullableBool:
		field.Append((*bool)(nil))
	case data.FieldTypeNullableInt64:
		field.Append((*int64)(nil))
	case data.FieldTypeNullableFloat64:
		field.Append((*float64)(nil))
	case data.FieldTypeNullableString:
		field.Append((*string)(nil))
	case data.FieldTypeNullableTime:
		field.Append((*time.Time)(nil))
	default:
		field.Append((*string)(nil))
	}
}

func appendTimeValue(field *data.Field, val interface{}) {
	if val == nil {
		field.Append((*time.Time)(nil))
		return
	}

	if t, ok := parseTime(val); ok {
		field.Append(&t)
		return
	}
	field.Append((*time.Time)(nil))
}

func parseTime(val interface{}) (time.Time, bool) {
	switch v := val.(type) {
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return unixIntToTime(n), true
		}
		if f, err := v.Float64(); err == nil {
			return unixFloatToTime(f), true
		}
		return time.Time{}, false
	case int64:
		return unixIntToTime(v), true
	case int:
		return unixIntToTime(int64(v)), true
	case float64:
		return unixFloatToTime(v), true
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return time.Time{}, false
		}
		for _, layout := range timeLayouts {
			if t, err := time.Parse(layout, s); err == nil {
				return t.UTC(), true
			}
		}
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return unixIntToTime(n), true
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return unixFloatToTime(f), true
		}
		return time.Time{}, false
	default:
		return time.Time{}, false
	}
}

func unixIntToTime(v int64) time.Time {
	abs := v
	if abs < 0 {
		abs = -abs
	}
	switch {
	case abs < 1e12:
		return time.Unix(v, 0).UTC()
	case abs < 1e15:
		return time.UnixMilli(v).UTC()
	case abs < 1e18:
		return time.UnixMicro(v).UTC()
	default:
		return time.Unix(0, v).UTC()
	}
}

func unixFloatToTime(v float64) time.Time {
	// Detect whether the value is seconds, milliseconds, microseconds, or nanoseconds
	// by magnitude. Seconds: < 1e12, Milliseconds: < 1e15, Microseconds: < 1e18.
	abs := math.Abs(v)
	switch {
	case abs < 1e12:
		sec, frac := math.Modf(v)
		nsec := int64(math.Round(frac * 1e9))
		return time.Unix(int64(sec), nsec).UTC()
	case abs < 1e15:
		return time.UnixMilli(int64(math.Round(v))).UTC()
	case abs < 1e18:
		return time.UnixMicro(int64(math.Round(v))).UTC()
	default:
		return time.Unix(0, int64(v)).UTC()
	}
}

func toBool(val interface{}) (bool, bool) {
	switch v := val.(type) {
	case bool:
		return v, true
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n != 0, true
		}
		return false, false
	case int64:
		return v != 0, true
	case int:
		return v != 0, true
	case float64:
		return v != 0, true
	case string:
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		return b, err == nil
	default:
		return false, false
	}
}

func toInt64(val interface{}) (int64, bool) {
	switch v := val.(type) {
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n, true
		}
		if f, err := v.Float64(); err == nil {
			return int64(f), true
		}
		return 0, false
	case int64:
		return v, true
	case int:
		return int64(v), true
	case float64:
		return int64(v), true
	case bool:
		if v {
			return 1, true
		}
		return 0, true
	case string:
		s := strings.TrimSpace(v)
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n, true
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return int64(f), true
		}
		return 0, false
	default:
		return 0, false
	}
}

func toFloat64(val interface{}) (float64, bool) {
	switch v := val.(type) {
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	case float64:
		return v, true
	case int64:
		return float64(v), true
	case int:
		return float64(v), true
	case bool:
		if v {
			return 1, true
		}
		return 0, true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func toString(val interface{}) string {
	switch v := val.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}
