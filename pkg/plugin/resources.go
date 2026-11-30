package plugin

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// ColumnInfo represents column metadata returned by the /columns endpoint.
type ColumnInfo struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

func (d *Datasource) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/tables", d.handleTables)
	mux.HandleFunc("/columns", d.handleColumns)
}

func (d *Datasource) handleTables(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	resp, err := d.client.Query(ctx, "SELECT name FROM sqlite_master WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		log.DefaultLogger.Error("Failed to query tables", "error", err)
		http.Error(w, genericQueryErrorMessage, http.StatusInternalServerError)
		return
	}

	if resp.Error != "" || len(resp.Results) == 0 || resp.Results[0].ErrorMessage() != "" {
		errMsg := resp.Error
		if errMsg == "" {
			if len(resp.Results) > 0 {
				errMsg = resp.Results[0].ErrorMessage()
			} else {
				errMsg = "no results"
			}
		}
		log.DefaultLogger.Error("Failed to load tables from rqlite", "error", errMsg)
		http.Error(w, genericQueryErrorMessage, http.StatusInternalServerError)
		return
	}

	tables := make([]string, 0, len(resp.Results[0].Values))
	for _, row := range resp.Results[0].Values {
		if len(row) > 0 {
			if name, ok := row[0].(string); ok {
				tables = append(tables, name)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tables)
}

func (d *Datasource) handleColumns(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	table := r.URL.Query().Get("table")
	if table == "" {
		http.Error(w, "table parameter is required", http.StatusBadRequest)
		return
	}
	if !isSafeTableName(table) {
		http.Error(w, "invalid table parameter", http.StatusBadRequest)
		return
	}

	// Use PRAGMA table_info to get column information.
	// PRAGMA returns: cid, name, type, notnull, dflt_value, pk
	resp, err := d.client.Query(ctx, "PRAGMA table_info("+quoteIdentifier(table)+")")
	if err != nil {
		log.DefaultLogger.Error("Failed to query columns", "error", err)
		http.Error(w, genericQueryErrorMessage, http.StatusInternalServerError)
		return
	}

	if resp.Error != "" || len(resp.Results) == 0 || resp.Results[0].ErrorMessage() != "" {
		errMsg := resp.Error
		if errMsg == "" {
			if len(resp.Results) > 0 {
				errMsg = resp.Results[0].ErrorMessage()
			} else {
				errMsg = "no results"
			}
		}
		log.DefaultLogger.Error("Failed to load columns from rqlite", "error", errMsg, "table", table)
		http.Error(w, genericQueryErrorMessage, http.StatusInternalServerError)
		return
	}

	// Find column indexes for name and type
	nameIdx := -1
	typeIdx := -1
	for i, col := range resp.Results[0].Columns {
		switch col {
		case "name":
			nameIdx = i
		case "type":
			typeIdx = i
		}
	}

	if nameIdx < 0 {
		http.Error(w, "unexpected PRAGMA result format", http.StatusInternalServerError)
		return
	}

	columns := make([]ColumnInfo, 0, len(resp.Results[0].Values))
	for _, row := range resp.Results[0].Values {
		col := ColumnInfo{}
		if nameIdx < len(row) {
			if name, ok := row[nameIdx].(string); ok {
				col.Name = name
			}
		}
		if typeIdx >= 0 && typeIdx < len(row) {
			if typ, ok := row[typeIdx].(string); ok {
				col.Type = typ
			}
		}
		columns = append(columns, col)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(columns)
}

func isSafeTableName(table string) bool {
	if table == "" || len(table) > 256 {
		return false
	}
	for _, r := range table {
		if r < 0x20 || r == 0x7f || r == ';' {
			return false
		}
	}
	return true
}

func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
