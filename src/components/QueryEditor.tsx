import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { css } from '@emotion/css';
import { GrafanaTheme2, QueryEditorProps, SelectableValue } from '@grafana/data';
import {
  type MonacoEditor,
  type CodeEditorSuggestionItem,
  CodeEditorSuggestionItemKind,
  Alert,
  CodeEditor,
  InlineField,
  InlineFieldRow,
  Input,
  RadioButtonGroup,
  Combobox,
  type ComboboxOption,
  Collapse,
  Modal,
  Button,
  ConfirmModal,
  Stack,
  useStyles2,
} from '@grafana/ui';
import { format as formatSQL } from 'sql-formatter';
import { DataSource } from '../datasource';
import {
  RqliteDataSourceOptions,
  RqliteQuery,
  EditorMode,
  QueryFormat,
  ColumnInfo,
  ColumnSelection,
  WhereCondition,
  OrderByClause,
} from '../types';
import { TableSelect } from './visual-query-builder/TableSelect';
import { ColumnSelect } from './visual-query-builder/ColumnSelect';
import { WhereEditor } from './visual-query-builder/WhereEditor';
import { OrderBySelect } from './visual-query-builder/OrderBySelect';
import { GroupBySelect } from './visual-query-builder/GroupBySelect';
import { SQLPreview } from './visual-query-builder/SQLPreview';
import { generateSQLWithValidation } from './visual-query-builder/sqlGenerator';
import { QUERY_CODE_EDITOR_HEIGHT } from './codeEditorHeights';

type Props = QueryEditorProps<DataSource, RqliteQuery, RqliteDataSourceOptions>;

const editorModeOptions: Array<SelectableValue<EditorMode>> = [
  { label: 'Code', value: 'code' },
  { label: 'Builder', value: 'builder' },
];

const formatOptions: Array<ComboboxOption<string>> = [
  { label: 'Table', value: 'table' },
  { label: 'Time series', value: 'time_series' },
];

const MACRO_SUGGESTIONS: CodeEditorSuggestionItem[] = [
  {
    label: '$__timeFilter(column)',
    kind: CodeEditorSuggestionItemKind.Method,
    detail: 'Unix seconds range filter',
    documentation: 'Expands to (column >= <from> AND column <= <to>) using Unix epoch seconds.',
    insertText: '$__timeFilter(${1:time})',
  },
  {
    label: '$__timeFilterIso(column)',
    kind: CodeEditorSuggestionItemKind.Method,
    detail: 'ISO-8601 / RFC3339 range filter',
    documentation: "Expands to (column >= '<from>' AND column <= '<to>') using RFC3339 UTC strings.",
    insertText: '$__timeFilterIso(${1:time})',
  },
  {
    label: '$__unixEpochFilter(column)',
    kind: CodeEditorSuggestionItemKind.Method,
    detail: 'Unix seconds range filter',
    documentation: 'Alias for $__timeFilter(column).',
    insertText: '$__unixEpochFilter(${1:time})',
  },
  {
    label: '$__unixEpochMilliFilter(column)',
    kind: CodeEditorSuggestionItemKind.Method,
    detail: 'Unix milliseconds range filter',
    documentation: 'Expands to (column >= <fromMs> AND column <= <toMs>) using Unix epoch milliseconds.',
    insertText: '$__unixEpochMilliFilter(${1:time})',
  },
  {
    label: '$__timeGroup(column, interval)',
    kind: CodeEditorSuggestionItemKind.Method,
    detail: 'Bucket timestamps by interval',
    documentation: 'Expands to (CAST(column / N AS INTEGER) * N). Supports e.g. 5m, 1h, 1d, $__interval.',
    insertText: '$__timeGroup(${1:time}, ${2:$__interval})',
  },
  {
    label: '$__timeFrom',
    kind: CodeEditorSuggestionItemKind.Constant,
    detail: 'Range start (Unix seconds)',
  },
  {
    label: '$__timeTo',
    kind: CodeEditorSuggestionItemKind.Constant,
    detail: 'Range end (Unix seconds)',
  },
  {
    label: '$__timeFromIso',
    kind: CodeEditorSuggestionItemKind.Constant,
    detail: 'Range start (RFC3339 string)',
  },
  {
    label: '$__timeToIso',
    kind: CodeEditorSuggestionItemKind.Constant,
    detail: 'Range end (RFC3339 string)',
  },
];

function parseTimeColumns(raw: string): string[] {
  return raw
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean);
}

function arraysEqual(a: string[], b: string[]): boolean {
  return a.length === b.length && a.every((v, i) => v === b[i]);
}

export function QueryEditor({ query, onChange, onRunQuery, datasource }: Props) {
  const styles = useStyles2(getStyles);
  const {
    rawSql = '',
    format = 'table',
    timeColumns = ['time'],
    editorMode = 'code',
    table = '',
    columns = [],
    whereClause = [],
    groupBy = [],
    orderBy = [],
    limit = '',
    offset = '',
  } = query;

  const [macroRefOpen, setMacroRefOpen] = useState(false);
  const [whereOpen, setWhereOpen] = useState(whereClause.length > 0);
  const [groupByOpen, setGroupByOpen] = useState(groupBy.length > 0);
  const [orderByOpen, setOrderByOpen] = useState(orderBy.length > 0);
  const [previewOpen, setPreviewOpen] = useState(true);
  const [expandedEditor, setExpandedEditor] = useState(false);
  const [expandedSql, setExpandedSql] = useState(rawSql);
  const [confirmSwitchOpen, setConfirmSwitchOpen] = useState(false);

  // Local draft string for Time columns while editing so users can type commas and spaces freely
  const [timeColumnsDraft, setTimeColumnsDraft] = useState<string | null>(null);
  const timeColumnsInput = timeColumnsDraft ?? timeColumns.join(', ');

  // Shared table list (for SQL autocomplete and TableSelect) and column metadata (for builder sub-components)
  const [fetchedTables, setFetchedTables] = useState<{ datasource: DataSource; tables: string[] } | null>(null);
  const [fetchedColumns, setFetchedColumns] = useState<{ table: string; columns: ColumnInfo[] } | null>(null);

  const knownTables = useMemo(
    () => (fetchedTables?.datasource === datasource ? fetchedTables.tables : []),
    [fetchedTables, datasource]
  );
  const tablesLoading = fetchedTables?.datasource !== datasource;
  const availableColumns = table && fetchedColumns?.table === table ? fetchedColumns.columns : [];
  const columnsLoading = Boolean(table) && fetchedColumns?.table !== table;

  useEffect(() => {
    let cancelled = false;
    datasource
      .getTables()
      .then((result) => {
        if (!cancelled) {
          setFetchedTables({ datasource, tables: result });
        }
      })
      .catch(() => {
        if (!cancelled) {
          setFetchedTables({ datasource, tables: [] });
        }
      });
    return () => {
      cancelled = true;
    };
  }, [datasource]);

  useEffect(() => {
    if (!table) {
      return;
    }
    let cancelled = false;
    datasource
      .getColumns(table)
      .then((cols) => {
        if (!cancelled) {
          setFetchedColumns({ table, columns: cols });
        }
      })
      .catch(() => {
        if (!cancelled) {
          setFetchedColumns({ table, columns: [] });
        }
      });
    return () => {
      cancelled = true;
    };
  }, [datasource, table]);

  // Keep refs to Monaco editor and latest callbacks to avoid stale closures in Ctrl+Enter / Format
  const editorRef = useRef<MonacoEditor | null>(null);
  const latestPropsRef = useRef({ query, onChange, onRunQuery });
  useEffect(() => {
    latestPropsRef.current = { query, onChange, onRunQuery };
  }, [query, onChange, onRunQuery]);

  // Generate SQL from builder state and sync to rawSql
  const { sql: generatedSQL, error: builderError } = useMemo(
    () => generateSQLWithValidation({ table, columns, whereClause, groupBy, orderBy, limit, offset }),
    [table, columns, whereClause, groupBy, orderBy, limit, offset]
  );

  useEffect(() => {
    if (editorMode === 'builder' && generatedSQL !== rawSql) {
      onChange({ ...query, rawSql: generatedSQL });
    }
  }, [editorMode, generatedSQL]); // eslint-disable-line react-hooks/exhaustive-deps

  const onEditorModeChange = useCallback(
    (mode: EditorMode) => {
      if (mode === 'builder' && editorMode === 'code' && rawSql.trim()) {
        setConfirmSwitchOpen(true);
        return;
      }
      onChange({ ...query, editorMode: mode });
    },
    [onChange, query, editorMode, rawSql]
  );

  const onConfirmSwitch = useCallback(() => {
    setConfirmSwitchOpen(false);
    onChange({ ...query, editorMode: 'builder' });
  }, [onChange, query]);

  const onFormatChange = useCallback(
    (option: ComboboxOption<string>) => {
      onChange({ ...query, format: (option.value as QueryFormat) || 'table' });
      onRunQuery();
    },
    [onChange, onRunQuery, query]
  );

  const onTimeColumnsChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      const nextRaw = event.target.value;
      setTimeColumnsDraft(nextRaw);
      const parsed = parseTimeColumns(nextRaw);
      if (!arraysEqual(parsed, timeColumns)) {
        onChange({ ...query, timeColumns: parsed });
      }
    },
    [onChange, query, timeColumns]
  );

  const onTimeColumnsBlur = useCallback(() => {
    if (timeColumnsDraft === null) {
      return;
    }
    const parsed = parseTimeColumns(timeColumnsDraft);
    setTimeColumnsDraft(null);
    if (!arraysEqual(parsed, timeColumns)) {
      onChange({ ...query, timeColumns: parsed });
    }
  }, [onChange, query, timeColumns, timeColumnsDraft]);

  const onRawSqlChange = useCallback(
    (sql: string) => {
      const { query: currentQuery, onChange: currentOnChange } = latestPropsRef.current;
      if (sql !== currentQuery.rawSql) {
        currentOnChange({ ...currentQuery, rawSql: sql });
      }
    },
    []
  );

  const onTableChange = useCallback(
    (t: string) => {
      onChange({ ...query, table: t, columns: [], whereClause: [], groupBy: [], orderBy: [] });
    },
    [onChange, query]
  );

  const onColumnsChange = useCallback(
    (cols: ColumnSelection[]) => {
      onChange({ ...query, columns: cols });
    },
    [onChange, query]
  );

  const onWhereChange = useCallback(
    (conditions: WhereCondition[]) => {
      onChange({ ...query, whereClause: conditions });
    },
    [onChange, query]
  );

  const onGroupByChange = useCallback(
    (groups: string[]) => {
      onChange({ ...query, groupBy: groups });
    },
    [onChange, query]
  );

  const onOrderByChange = useCallback(
    (ob: OrderByClause[]) => {
      onChange({ ...query, orderBy: ob });
    },
    [onChange, query]
  );

  const onLimitChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      onChange({ ...query, limit: event.target.value });
    },
    [onChange, query]
  );

  const onOffsetChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      onChange({ ...query, offset: event.target.value });
    },
    [onChange, query]
  );

  const onFormatSQL = useCallback(() => {
    const currentSql = editorRef.current?.getValue() ?? rawSql;
    try {
      const formatted = formatSQL(currentSql, { language: 'sqlite' });
      onChange({ ...query, rawSql: formatted });
    } catch {
      // If formatting fails, leave SQL unchanged
    }
  }, [rawSql, onChange, query]);

  const onRunQueryClick = useCallback(() => {
    const { query: currentQuery, onChange: currentOnChange, onRunQuery: currentRun } = latestPropsRef.current;
    if (currentQuery.editorMode !== 'builder' && editorRef.current) {
      const currentValue = editorRef.current.getValue();
      if (currentValue !== currentQuery.rawSql) {
        currentOnChange({ ...currentQuery, rawSql: currentValue });
      }
    }
    currentRun();
  }, []);

  const onEditorDidMount = useCallback((editor: MonacoEditor) => {
    editorRef.current = editor;
    editor.addAction({
      id: 'run-query',
      label: 'Run Query',
      keybindings: [
        // Monaco KeyMod.CtrlCmd | Monaco KeyCode.Enter
        // CtrlCmd = 2048, Enter = 3
        2048 | 3,
      ],
      run: () => {
        const { query: currentQuery, onChange: currentOnChange, onRunQuery: currentRun } = latestPropsRef.current;
        const currentValue = editor.getValue();
        if (currentValue !== currentQuery.rawSql) {
          currentOnChange({ ...currentQuery, rawSql: currentValue });
        }
        currentRun();
      },
    });
  }, []);

  const onEditorWillUnmount = useCallback(() => {
    editorRef.current = null;
  }, []);

  const getSuggestions = useCallback((): CodeEditorSuggestionItem[] => {
    const tableSuggestions: CodeEditorSuggestionItem[] = knownTables.map((t) => ({
      label: t,
      kind: CodeEditorSuggestionItemKind.Field,
      detail: 'Table / View',
    }));
    return [...MACRO_SUGGESTIONS, ...tableSuggestions];
  }, [knownTables]);

  const onExpandedEditorOpen = useCallback(() => {
    setExpandedSql(editorRef.current?.getValue() ?? rawSql);
    setExpandedEditor(true);
  }, [rawSql]);

  const onExpandedEditorApply = useCallback(() => {
    onChange({ ...query, rawSql: expandedSql });
    setExpandedEditor(false);
  }, [onChange, query, expandedSql]);

  return (
    <div>
      <InlineFieldRow>
        <InlineField label="Mode" labelWidth={12}>
          <RadioButtonGroup options={editorModeOptions} value={editorMode} onChange={onEditorModeChange} />
        </InlineField>
        <InlineField label="Format" labelWidth={12}>
          <Combobox options={formatOptions} value={format} onChange={onFormatChange} width={20} />
        </InlineField>
        <InlineField label="Time columns" labelWidth={18} tooltip="Comma-separated list of columns to parse as time">
          <Input
            value={timeColumnsInput}
            onChange={onTimeColumnsChange}
            onBlur={onTimeColumnsBlur}
            placeholder="time"
            width={30}
          />
        </InlineField>
        <Button variant="primary" size="md" icon="play" onClick={onRunQueryClick}>
          Run query
        </Button>
      </InlineFieldRow>

      {editorMode === 'code' && (
        <>
          <Stack direction="row" gap={1} alignItems="center" wrap="wrap">
            <Button variant="secondary" size="sm" icon="brackets-curly" onClick={onFormatSQL}>
              Format
            </Button>
            <Button variant="secondary" size="sm" icon="expand-arrows" onClick={onExpandedEditorOpen}>
              Expand
            </Button>
            <span className={styles.editorHint}>Ctrl+Enter to run</span>
          </Stack>
          <CodeEditor
            value={rawSql}
            language="sql"
            height={QUERY_CODE_EDITOR_HEIGHT}
            onChange={onRawSqlChange}
            onBlur={onRawSqlChange}
            onSave={onRawSqlChange}
            onEditorDidMount={onEditorDidMount}
            onEditorWillUnmount={onEditorWillUnmount}
            getSuggestions={getSuggestions}
            showMiniMap={false}
            showLineNumbers
          />
          <Collapse label="Macro Reference" isOpen={macroRefOpen} onToggle={() => setMacroRefOpen(!macroRefOpen)}>
            <pre className={styles.macroReference}>
              {`$__timeFilter(col)            → (col >= <from> AND col <= <to>)  (Unix seconds)
$__timeFilterIso(col)         → (col >= '<from>' AND col <= '<to>')  (RFC3339 UTC)
$__unixEpochFilter(col)       → alias for $__timeFilter(col)
$__unixEpochMilliFilter(col)  → (col >= <fromMs> AND col <= <toMs>)  (Unix ms)
$__timeGroup(col, 5m)         → (CAST(col / 300 AS INTEGER) * 300)
$__timeFrom / $__timeTo       → Unix epoch seconds (optional () suffix)
$__timeFromIso / $__timeToIso → RFC3339 UTC string literals`}
            </pre>
          </Collapse>
          <Modal title="Edit SQL" isOpen={expandedEditor} onDismiss={() => setExpandedEditor(false)}>
            <CodeEditor
              value={expandedSql}
              language="sql"
              height="60vh"
              onChange={setExpandedSql}
              onBlur={setExpandedSql}
              onSave={setExpandedSql}
              getSuggestions={getSuggestions}
              showMiniMap={false}
              showLineNumbers
            />
            <Modal.ButtonRow>
              <Button variant="secondary" onClick={() => setExpandedEditor(false)}>
                Cancel
              </Button>
              <Button variant="primary" onClick={onExpandedEditorApply}>
                Apply
              </Button>
            </Modal.ButtonRow>
          </Modal>
        </>
      )}

      {editorMode === 'builder' && (
        <div>
          <TableSelect tables={knownTables} loading={tablesLoading} value={table} onChange={onTableChange} />
          <ColumnSelect
            availableColumns={availableColumns}
            loading={columnsLoading}
            value={columns}
            onChange={onColumnsChange}
          />
          <Collapse label="WHERE" isOpen={whereOpen} onToggle={() => setWhereOpen(!whereOpen)}>
            <WhereEditor
              availableColumns={availableColumns}
              loading={columnsLoading}
              value={whereClause}
              onChange={onWhereChange}
            />
          </Collapse>
          <Collapse label="GROUP BY" isOpen={groupByOpen} onToggle={() => setGroupByOpen(!groupByOpen)}>
            <GroupBySelect
              availableColumns={availableColumns}
              loading={columnsLoading}
              value={groupBy}
              onChange={onGroupByChange}
            />
          </Collapse>
          <Collapse label="ORDER BY" isOpen={orderByOpen} onToggle={() => setOrderByOpen(!orderByOpen)}>
            <OrderBySelect
              availableColumns={availableColumns}
              loading={columnsLoading}
              value={orderBy}
              onChange={onOrderByChange}
            />
          </Collapse>
          <InlineFieldRow>
            <InlineField label="LIMIT" labelWidth={12}>
              <Input value={limit} onChange={onLimitChange} placeholder="e.g. 100" width={15} />
            </InlineField>
            <InlineField label="OFFSET" labelWidth={12}>
              <Input value={offset} onChange={onOffsetChange} placeholder="e.g. 0" width={15} />
            </InlineField>
          </InlineFieldRow>
          {builderError && <Alert title={builderError} severity="warning" />}
          <Collapse label="SQL Preview" isOpen={previewOpen} onToggle={() => setPreviewOpen(!previewOpen)}>
            <SQLPreview sql={generatedSQL} />
          </Collapse>
        </div>
      )}

      <ConfirmModal
        isOpen={confirmSwitchOpen}
        title="Switch to Builder mode?"
        body="Switching to Builder mode will discard any manual SQL edits. The query will be rebuilt from the builder fields."
        confirmText="Switch"
        onConfirm={onConfirmSwitch}
        onDismiss={() => setConfirmSwitchOpen(false)}
      />
    </div>
  );
}

const getStyles = (theme: GrafanaTheme2) => ({
  editorHint: css({
    color: theme.colors.text.secondary,
    fontSize: theme.typography.bodySmall.fontSize,
  }),
  macroReference: css({
    background: theme.colors.background.secondary,
    fontSize: theme.typography.bodySmall.fontSize,
    margin: 0,
    padding: theme.spacing(1),
    whiteSpace: 'pre-wrap',
  }),
});
