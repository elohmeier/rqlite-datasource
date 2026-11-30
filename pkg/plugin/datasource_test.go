package plugin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
)

func TestDatasource_QueryData(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := RqliteQueryResponse{
			Results: []RqliteResult{
				{
					Columns: []string{"time", "value"},
					Types:   []string{"integer", "real"},
					Values: [][]interface{}{
						{float64(1700000000), float64(42.5)},
						{float64(1700000060), float64(43.1)},
					},
				},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "weak",
		},
		settings: PluginSettings{ConsistencyLevel: "weak"},
	}

	qm := QueryModel{
		RawSQL:      "SELECT time, value FROM metrics WHERE $__timeFilter(time)",
		Format:      "time_series",
		TimeColumns: []string{"time"},
	}
	qmJSON, _ := json.Marshal(qm)

	req := &backend.QueryDataRequest{
		Queries: []backend.DataQuery{
			{
				RefID: "A",
				JSON:  qmJSON,
				TimeRange: backend.TimeRange{
					From: time.Unix(1700000000, 0),
					To:   time.Unix(1700000120, 0),
				},
			},
		},
	}

	resp, err := ds.QueryData(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	resA, ok := resp.Responses["A"]
	if !ok {
		t.Fatal("expected response for refID 'A'")
	}

	if resA.Error != nil {
		t.Fatalf("unexpected error in response: %v", resA.Error)
	}

	if len(resA.Frames) != 1 {
		t.Fatalf("expected 1 frame, got %d", len(resA.Frames))
	}

	frame := resA.Frames[0]
	if len(frame.Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(frame.Fields))
	}

	if frame.Fields[0].Len() != 2 {
		t.Errorf("expected 2 rows, got %d", frame.Fields[0].Len())
	}

	if frame.Meta == nil || frame.Meta.Type != data.FrameTypeTimeSeriesWide {
		t.Fatalf("expected wide time series frame meta, got %+v", frame.Meta)
	}
	expectedSQL := "SELECT time, value FROM metrics WHERE (time >= 1700000000 AND time <= 1700000120)"
	if frame.Meta.ExecutedQueryString != expectedSQL {
		t.Errorf("expected ExecutedQueryString %q, got %q", expectedSQL, frame.Meta.ExecutedQueryString)
	}
}

func TestDatasource_QueryData_LongToWideTimeSeries(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := RqliteQueryResponse{
			Results: []RqliteResult{
				{
					Columns: []string{"time", "host", "value"},
					Types:   []string{"integer", "text", "real"},
					Values: [][]interface{}{
						{float64(1700000000), "web-1", float64(10.0)},
						{float64(1700000000), "web-2", float64(20.0)},
						{float64(1700000060), "web-1", float64(15.0)},
					},
				},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "weak",
		},
	}

	qm := QueryModel{
		RawSQL:      "SELECT time, host, value FROM metrics ORDER BY time",
		Format:      "time_series",
		TimeColumns: []string{"time"},
	}
	qmJSON, _ := json.Marshal(qm)

	resp, err := ds.QueryData(context.Background(), &backend.QueryDataRequest{
		Queries: []backend.DataQuery{{RefID: "A", JSON: qmJSON}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	resA := resp.Responses["A"]
	if resA.Error != nil {
		t.Fatalf("unexpected error: %v", resA.Error)
	}
	frame := resA.Frames[0]
	// Wide frame should have 1 time field + 2 labeled value fields (web-1 and web-2)
	if len(frame.Fields) != 3 {
		t.Fatalf("expected 3 fields in wide frame (time + 2 series), got %d", len(frame.Fields))
	}
	if frame.Meta == nil || frame.Meta.Type != data.FrameTypeTimeSeriesWide {
		t.Fatalf("expected FrameTypeTimeSeriesWide, got %+v", frame.Meta)
	}
	if frame.Meta.ExecutedQueryString != qm.RawSQL {
		t.Errorf("expected ExecutedQueryString %q, got %q", qm.RawSQL, frame.Meta.ExecutedQueryString)
	}
}

func TestDatasource_QueryData_MultipleQueriesConcurrent(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var queries []string
		_ = json.NewDecoder(r.Body).Decode(&queries)
		resp := RqliteQueryResponse{
			Results: []RqliteResult{
				{
					Columns: []string{"sql"},
					Types:   []string{"text"},
					Values:  [][]interface{}{{queries[0]}},
				},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "weak",
		},
	}

	qA, _ := json.Marshal(QueryModel{RawSQL: "SELECT 'A'"})
	qB, _ := json.Marshal(QueryModel{RawSQL: "SELECT 'B'"})

	resp, err := ds.QueryData(context.Background(), &backend.QueryDataRequest{
		Queries: []backend.DataQuery{
			{RefID: "A", JSON: qA},
			{RefID: "B", JSON: qB},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := *resp.Responses["A"].Frames[0].Fields[0].At(0).(*string); got != "SELECT 'A'" {
		t.Errorf("expected query A result, got %q", got)
	}
	if got := *resp.Responses["B"].Frames[0].Fields[0].At(0).(*string); got != "SELECT 'B'" {
		t.Errorf("expected query B result, got %q", got)
	}
}

func TestDatasource_QueryData_TopLevelRqliteError(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"error":"stale read"}`))
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "none",
		},
	}

	qmJSON, _ := json.Marshal(QueryModel{RawSQL: "SELECT 1"})
	resp, err := ds.QueryData(context.Background(), &backend.QueryDataRequest{
		Queries: []backend.DataQuery{{RefID: "A", JSON: qmJSON}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	resA := resp.Responses["A"]
	if resA.Error == nil {
		t.Fatal("expected error for top-level rqlite error")
	}
	if !strings.Contains(resA.Error.Error(), "stale read") {
		t.Errorf("expected 'stale read' in error, got %q", resA.Error.Error())
	}
	if resA.Status != backend.StatusBadRequest {
		t.Errorf("expected StatusBadRequest, got %v", resA.Status)
	}
	if resA.ErrorSource != backend.ErrorSourceDownstream {
		t.Errorf("expected ErrorSourceDownstream, got %v", resA.ErrorSource)
	}
}

func TestDatasource_QueryData_StatementErrorV2(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"results":[{"error_v2":{"message":"no such table: missing"}}]}`))
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "weak",
		},
	}

	qmJSON, _ := json.Marshal(QueryModel{RawSQL: "SELECT * FROM missing"})
	resp, err := ds.QueryData(context.Background(), &backend.QueryDataRequest{
		Queries: []backend.DataQuery{{RefID: "A", JSON: qmJSON}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	resA := resp.Responses["A"]
	if resA.Error == nil || !strings.Contains(resA.Error.Error(), "no such table: missing") {
		t.Fatalf("expected error_v2 message, got %v", resA.Error)
	}
	if resA.Status != backend.StatusBadRequest || resA.ErrorSource != backend.ErrorSourceDownstream {
		t.Errorf("expected BadRequest/Downstream, got %v/%v", resA.Status, resA.ErrorSource)
	}
}

func TestDatasource_QueryData_EmptySQL(t *testing.T) {
	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       http.DefaultClient,
			baseURL:          "http://localhost:1234",
			consistencyLevel: "weak",
		},
	}

	qm := QueryModel{RawSQL: "   "}
	qmJSON, _ := json.Marshal(qm)

	req := &backend.QueryDataRequest{
		Queries: []backend.DataQuery{
			{
				RefID: "A",
				JSON:  qmJSON,
			},
		},
	}

	resp, err := ds.QueryData(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	resA := resp.Responses["A"]
	if resA.Error == nil {
		t.Fatal("expected error for empty SQL")
	}
}

func TestDatasource_QueryData_HidesBackendErrorDetails(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("dial tcp 10.0.0.12:4001: connect: connection refused"))
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "weak",
		},
	}

	qm := QueryModel{RawSQL: "SELECT 1"}
	qmJSON, _ := json.Marshal(qm)

	req := &backend.QueryDataRequest{
		Queries: []backend.DataQuery{
			{
				RefID: "A",
				JSON:  qmJSON,
			},
		},
	}

	resp, err := ds.QueryData(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	resA := resp.Responses["A"]
	if resA.Error == nil {
		t.Fatal("expected error response")
	}
	if strings.Contains(resA.Error.Error(), "10.0.0.12") {
		t.Fatalf("backend details leaked to client: %q", resA.Error.Error())
	}
	if !strings.Contains(resA.Error.Error(), genericQueryErrorMessage) {
		t.Fatalf("expected generic error message, got %q", resA.Error.Error())
	}
}

func TestDatasource_CheckHealth(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/readyz":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("[+]ok"))
		case "/db/query":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"results":[{"columns":["1"],"types":["integer"],"values":[[1]]}]}`))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "weak",
		},
	}

	result, err := ds.CheckHealth(context.Background(), &backend.CheckHealthRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != backend.HealthStatusOk {
		t.Errorf("expected OK status, got %v: %s", result.Status, result.Message)
	}
	if result.Message != "rqlite is ready" {
		t.Errorf("unexpected message: %s", result.Message)
	}
}

func TestDatasource_CheckHealth_QueryAuthFailure(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/readyz":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("[+]ok"))
		case "/db/query":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("unauthorized"))
		}
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "weak",
		},
	}

	result, err := ds.CheckHealth(context.Background(), &backend.CheckHealthRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != backend.HealthStatusError {
		t.Fatalf("expected Error status when /db/query returns 401, got %v", result.Status)
	}
	if result.Message != genericHealthErrorMessage {
		t.Fatalf("expected generic health message, got %q", result.Message)
	}
}

func TestDatasource_CheckHealth_Error(t *testing.T) {
	rqliteServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("dial tcp 10.0.0.12:4001: connect: connection refused"))
	}))
	defer rqliteServer.Close()

	ds := &Datasource{
		client: &RqliteClient{
			httpClient:       rqliteServer.Client(),
			baseURL:          rqliteServer.URL,
			consistencyLevel: "weak",
		},
	}

	result, err := ds.CheckHealth(context.Background(), &backend.CheckHealthRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Status != backend.HealthStatusError {
		t.Errorf("expected Error status, got %v", result.Status)
	}
	if result.Message != genericHealthErrorMessage {
		t.Fatalf("expected generic health message, got %q", result.Message)
	}
	if strings.Contains(result.Message, "10.0.0.12") {
		t.Fatalf("backend details leaked to client: %q", result.Message)
	}
}
