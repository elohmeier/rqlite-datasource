package plugin

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

func TestResultToFrame_BasicTypes(t *testing.T) {
	result := &RqliteResult{
		Columns: []string{"id", "name", "score", "active"},
		Types:   []string{"integer", "text", "real", "boolean"},
		Values: [][]interface{}{
			{json.Number("9007199254740993"), "alice", json.Number("9.5"), true},
			{json.Number("2"), "bob", json.Number("8.3"), false},
		},
	}

	frame, err := ResultToFrame(result, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(frame.Fields) != 4 {
		t.Fatalf("expected 4 fields, got %d", len(frame.Fields))
	}

	// Verify 64-bit integer precision (> 2^53)
	v := frame.Fields[0].At(0).(*int64)
	if *v != 9007199254740993 {
		t.Errorf("expected id=9007199254740993, got %d", *v)
	}
	name := frame.Fields[1].At(0).(*string)
	if *name != "alice" {
		t.Errorf("expected name='alice', got %q", *name)
	}
	score := frame.Fields[2].At(0).(*float64)
	if *score != 9.5 {
		t.Errorf("expected score=9.5, got %f", *score)
	}
	active := frame.Fields[3].At(0).(*bool)
	if active == nil || !*active {
		t.Errorf("expected active=true, got %v", active)
	}
}

func TestResultToFrame_InfersTypesWhenEmptyAndFirstRowNull(t *testing.T) {
	result := &RqliteResult{
		Columns: []string{"cnt", "avg_val", "flag", "label"},
		Types:   []string{"", "", "", ""},
		Values: [][]interface{}{
			{nil, nil, nil, nil},
			{json.Number("10"), json.Number("1"), true, "ok"},
			{json.Number("20"), json.Number("2.5"), false, "done"},
		},
	}

	frame, err := ResultToFrame(result, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if frame.Fields[0].Type() != data.FieldTypeNullableInt64 {
		t.Errorf("expected int64 for cnt, got %v", frame.Fields[0].Type())
	}
	if frame.Fields[1].Type() != data.FieldTypeNullableFloat64 {
		t.Errorf("expected float64 for mixed int/float avg_val, got %v", frame.Fields[1].Type())
	}
	if frame.Fields[2].Type() != data.FieldTypeNullableBool {
		t.Errorf("expected bool for flag, got %v", frame.Fields[2].Type())
	}
	if frame.Fields[3].Type() != data.FieldTypeNullableString {
		t.Errorf("expected string for label, got %v", frame.Fields[3].Type())
	}

	if frame.Fields[0].At(0).(*int64) != nil {
		t.Errorf("expected row 0 cnt=nil")
	}
	if got := *frame.Fields[0].At(1).(*int64); got != 10 {
		t.Errorf("expected row 1 cnt=10, got %d", got)
	}
	if got := *frame.Fields[1].At(2).(*float64); got != 2.5 {
		t.Errorf("expected row 2 avg_val=2.5, got %f", got)
	}
}

func TestResultToFrame_NullAndUnparseableNumericCoercion(t *testing.T) {
	result := &RqliteResult{
		Columns: []string{"id", "score"},
		Types:   []string{"integer", "real"},
		Values: [][]interface{}{
			{"42", "3.14"},
			{"not-a-number", "bad-float"},
			{nil, nil},
		},
	}

	frame, err := ResultToFrame(result, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := *frame.Fields[0].At(0).(*int64); got != 42 {
		t.Errorf("expected parsed int 42, got %d", got)
	}
	if got := *frame.Fields[1].At(0).(*float64); got != 3.14 {
		t.Errorf("expected parsed float 3.14, got %f", got)
	}
	// Unparseable string values should become nil rather than 0
	if frame.Fields[0].At(1).(*int64) != nil {
		t.Errorf("expected nil for unparseable int, got %v", frame.Fields[0].At(1))
	}
	if frame.Fields[1].At(1).(*float64) != nil {
		t.Errorf("expected nil for unparseable float, got %v", frame.Fields[1].At(1))
	}
}

func TestResultToFrame_TimeColumns_Formats(t *testing.T) {
	result := &RqliteResult{
		Columns: []string{"time", "value"},
		Types:   []string{"text", "real"},
		Values: [][]interface{}{
			{json.Number("1700000000"), float64(1.0)},
			{json.Number("1700000000123"), float64(2.0)},
			{json.Number("1700000000123456789"), float64(3.0)},
			{"2023-11-14T12:00:00Z", float64(4.0)},
			{"2023-11-14 12:00:00.250", float64(5.0)},
			{"not-a-timestamp", float64(6.0)},
			{nil, float64(7.0)},
		},
	}

	frame, err := ResultToFrame(result, []string{"time"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Seconds
	if got := frame.Fields[0].At(0).(*time.Time); got == nil || !got.Equal(time.Unix(1700000000, 0).UTC()) {
		t.Errorf("row 0 unexpected time: %v", got)
	}
	// Milliseconds
	if got := frame.Fields[0].At(1).(*time.Time); got == nil || !got.Equal(time.UnixMilli(1700000000123).UTC()) {
		t.Errorf("row 1 unexpected time: %v", got)
	}
	// Nanoseconds (exact int64 precision!)
	if got := frame.Fields[0].At(2).(*time.Time); got == nil || got.UnixNano() != 1700000000123456789 {
		t.Errorf("row 2 unexpected nanosecond time: %v", got)
	}
	// RFC3339
	expectedRFC, _ := time.Parse(time.RFC3339, "2023-11-14T12:00:00Z")
	if got := frame.Fields[0].At(3).(*time.Time); got == nil || !got.Equal(expectedRFC) {
		t.Errorf("row 3 unexpected time: %v", got)
	}
	// SQLite fractional datetime
	expectedFrac, _ := time.Parse("2006-01-02 15:04:05.999999999", "2023-11-14 12:00:00.250")
	if got := frame.Fields[0].At(4).(*time.Time); got == nil || !got.Equal(expectedFrac.UTC()) {
		t.Errorf("row 4 unexpected time: %v", got)
	}
	// Invalid timestamp becomes nil (not 0001-01-01)
	if got := frame.Fields[0].At(5).(*time.Time); got != nil {
		t.Errorf("row 5 expected nil for invalid timestamp, got %v", got)
	}
	// Explicit NULL
	if got := frame.Fields[0].At(6).(*time.Time); got != nil {
		t.Errorf("row 6 expected nil time, got %v", got)
	}
}

func TestResultToFrame_Error(t *testing.T) {
	result := &RqliteResult{
		Error: "some SQL error",
	}

	if _, err := ResultToFrame(result, nil); err == nil {
		t.Fatal("expected error, got nil")
	}

	resultV2 := &RqliteResult{
		ErrorV2: &RqliteErrorV2{Message: "v2 SQL error"},
	}
	if _, err := ResultToFrame(resultV2, nil); err == nil {
		t.Fatal("expected error for error_v2, got nil")
	}
}

func TestResultToFrame_EmptyResult(t *testing.T) {
	result := &RqliteResult{
		Columns: []string{"id", "name"},
		Types:   []string{"integer", "text"},
		Values:  [][]interface{}{},
	}

	frame, err := ResultToFrame(result, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if frame.Fields[0].Len() != 0 {
		t.Errorf("expected 0 rows, got %d", frame.Fields[0].Len())
	}
}
