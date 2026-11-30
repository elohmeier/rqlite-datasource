package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/backend/resource/httpadapter"
	"github.com/grafana/grafana-plugin-sdk-go/data"
)

const (
	genericQueryErrorMessage  = "Query failed, see Grafana server log for details"
	genericHealthErrorMessage = "Health check failed, see Grafana server log for details"
)

var (
	_ backend.QueryDataHandler      = (*Datasource)(nil)
	_ backend.CheckHealthHandler    = (*Datasource)(nil)
	_ backend.CallResourceHandler   = (*Datasource)(nil)
	_ instancemgmt.InstanceDisposer = (*Datasource)(nil)
)

// Datasource is the rqlite datasource plugin implementation.
type Datasource struct {
	client          *RqliteClient
	resourceHandler backend.CallResourceHandler
	settings        PluginSettings
}

// NewDatasource creates a new datasource instance.
func NewDatasource(ctx context.Context, settings backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	var pluginSettings PluginSettings
	if len(settings.JSONData) > 0 {
		if err := json.Unmarshal(settings.JSONData, &pluginSettings); err != nil {
			return nil, fmt.Errorf("unmarshaling settings: %w", err)
		}
	}

	httpOpts, err := settings.HTTPClientOptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting HTTP client options: %w", err)
	}

	client, err := NewRqliteClient(settings.URL, pluginSettings, httpOpts)
	if err != nil {
		return nil, fmt.Errorf("creating rqlite client: %w", err)
	}

	ds := &Datasource{
		client:   client,
		settings: pluginSettings,
	}

	mux := http.NewServeMux()
	ds.registerRoutes(mux)
	ds.resourceHandler = httpadapter.New(mux)

	return ds, nil
}

// Dispose cleans up resources.
func (d *Datasource) Dispose() {}

// QueryData handles multiple queries and returns multiple responses.
func (d *Datasource) QueryData(ctx context.Context, req *backend.QueryDataRequest) (*backend.QueryDataResponse, error) {
	response := backend.NewQueryDataResponse()

	if len(req.Queries) == 1 {
		q := req.Queries[0]
		response.Responses[q.RefID] = d.query(ctx, q)
		return response, nil
	}

	results := make([]backend.DataResponse, len(req.Queries))
	var wg sync.WaitGroup
	for i, q := range req.Queries {
		wg.Add(1)
		go func(idx int, dq backend.DataQuery) {
			defer wg.Done()
			results[idx] = d.query(ctx, dq)
		}(i, q)
	}
	wg.Wait()

	for i, q := range req.Queries {
		response.Responses[q.RefID] = results[i]
	}

	return response, nil
}

func (d *Datasource) query(ctx context.Context, query backend.DataQuery) backend.DataResponse {
	var qm QueryModel
	if err := json.Unmarshal(query.JSON, &qm); err != nil {
		return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, fmt.Sprintf("json unmarshal: %v", err))
	}

	rawSQL := strings.TrimSpace(qm.RawSQL)
	if rawSQL == "" {
		return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, "query is empty")
	}

	// Apply macros
	rawSQL = ApplyMacros(rawSQL, query.TimeRange, query.Interval.Milliseconds())

	// Execute query
	result, err := d.client.Query(ctx, rawSQL)
	if err != nil {
		log.DefaultLogger.Error("Failed to execute query", "error", err, "refID", query.RefID)
		return backend.ErrDataResponseWithSource(backend.StatusInternal, backend.ErrorSourceDownstream, genericQueryErrorMessage)
	}

	if result.Error != "" {
		return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, fmt.Sprintf("rqlite query error: %s", result.Error))
	}

	if len(result.Results) == 0 {
		return backend.DataResponse{}
	}

	if errMsg := result.Results[0].ErrorMessage(); errMsg != "" {
		return backend.ErrDataResponseWithSource(backend.StatusBadRequest, backend.ErrorSourceDownstream, fmt.Sprintf("rqlite query error: %s", errMsg))
	}

	// Convert to data frame
	frame, err := ResultToFrame(&result.Results[0], qm.TimeColumns)
	if err != nil {
		return backend.ErrDataResponseWithSource(backend.StatusInternal, backend.ErrorSourcePlugin, fmt.Sprintf("converting result: %v", err))
	}

	frame.Meta = &data.FrameMeta{
		ExecutedQueryString: rawSQL,
	}

	if qm.Format == "time_series" {
		frame = formatTimeSeriesFrame(frame, rawSQL)
	}

	return backend.DataResponse{Frames: data.Frames{frame}}
}

func formatTimeSeriesFrame(frame *data.Frame, rawSQL string) *data.Frame {
	tsSchema := frame.TimeSeriesSchema()
	if tsSchema.Type == data.TimeSeriesTypeLong {
		if wideFrame, err := data.LongToWide(frame, nil); err == nil {
			wideFrame.Meta = &data.FrameMeta{
				Type:                data.FrameTypeTimeSeriesWide,
				TypeVersion:         data.FrameTypeVersion{0, 1},
				ExecutedQueryString: rawSQL,
			}
			return wideFrame
		}
	}

	frame.Meta.Type = data.FrameTypeTimeSeriesWide
	frame.Meta.TypeVersion = data.FrameTypeVersion{0, 1}
	return frame
}

// CheckHealth handles health checks.
func (d *Datasource) CheckHealth(ctx context.Context, _ *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	if err := d.client.CheckReady(ctx); err != nil {
		log.DefaultLogger.Error("rqlite health check failed", "error", err)
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: genericHealthErrorMessage,
		}, nil
	}

	resp, err := d.client.Query(ctx, "SELECT 1")
	if err != nil {
		log.DefaultLogger.Error("rqlite health query failed", "error", err)
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: genericHealthErrorMessage,
		}, nil
	}
	if resp.Error != "" {
		log.DefaultLogger.Error("rqlite health query returned error", "error", resp.Error)
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: genericHealthErrorMessage,
		}, nil
	}
	if len(resp.Results) > 0 {
		if errMsg := resp.Results[0].ErrorMessage(); errMsg != "" {
			log.DefaultLogger.Error("rqlite health query statement failed", "error", errMsg)
			return &backend.CheckHealthResult{
				Status:  backend.HealthStatusError,
				Message: genericHealthErrorMessage,
			}, nil
		}
	}

	return &backend.CheckHealthResult{
		Status:  backend.HealthStatusOk,
		Message: "rqlite is ready",
	}, nil
}

// CallResource handles resource calls for the visual query builder.
func (d *Datasource) CallResource(ctx context.Context, req *backend.CallResourceRequest, sender backend.CallResourceResponseSender) error {
	return d.resourceHandler.CallResource(ctx, req, sender)
}
