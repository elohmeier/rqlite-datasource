import React from 'react';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

import { QueryEditor } from './QueryEditor';
import { DEFAULT_QUERY, RqliteQuery } from '../types';
import type { DataSource } from '../datasource';

jest.mock('@grafana/ui', () => {
  const actual = jest.requireActual('@grafana/ui');
  return {
    ...actual,
    CodeEditor: ({ value, onChange }: { value: string; onChange?: (v: string) => void }) => (
      <textarea
        data-testid="mock-code-editor"
        value={value}
        onChange={(e) => onChange?.(e.target.value)}
      />
    ),
  };
});

function createQuery(overrides: Partial<RqliteQuery> = {}): RqliteQuery {
  return {
    ...(DEFAULT_QUERY as RqliteQuery),
    refId: 'A',
    ...overrides,
  };
}

function createMockDatasource() {
  return {
    getTables: jest.fn().mockResolvedValue(['metrics', 'events']),
    getColumns: jest.fn().mockResolvedValue([
      { name: 'time', type: 'INTEGER' },
      { name: 'value', type: 'REAL' },
    ]),
  } as unknown as DataSource;
}

describe('QueryEditor', () => {
  it('allows typing commas and multiple values in Time columns input', async () => {
    const datasource = createMockDatasource();
    const onRunQuery = jest.fn();
    let currentQuery = createQuery({ timeColumns: ['time'] });

    const { rerender } = render(
      <QueryEditor
        datasource={datasource}
        query={currentQuery}
        onChange={(next) => {
          currentQuery = next;
        }}
        onRunQuery={onRunQuery}
      />
    );

    const input = screen.getByPlaceholderText('time') as HTMLInputElement;
    expect(input.value).toBe('time');

    fireEvent.change(input, { target: { value: 'time, ' } });
    rerender(
      <QueryEditor
        datasource={datasource}
        query={currentQuery}
        onChange={(next) => {
          currentQuery = next;
        }}
        onRunQuery={onRunQuery}
      />
    );
    expect(input.value).toBe('time, ');

    fireEvent.change(input, { target: { value: 'time, created_at' } });
    expect(currentQuery.timeColumns).toEqual(['time', 'created_at']);
    await waitFor(() => {
      expect(datasource.getTables).toHaveBeenCalledTimes(1);
    });
  });

  it('fetches tables and columns only once per selected table in builder mode and validates LIMIT', async () => {
    const datasource = createMockDatasource();
    const onChange = jest.fn();
    const onRunQuery = jest.fn();

    render(
      <QueryEditor
        datasource={datasource}
        query={createQuery({ editorMode: 'builder', table: 'metrics', limit: 'abc' })}
        onChange={onChange}
        onRunQuery={onRunQuery}
      />
    );

    await waitFor(() => {
      expect(datasource.getTables).toHaveBeenCalledTimes(1);
      expect(datasource.getColumns).toHaveBeenCalledTimes(1);
    });
    expect(datasource.getColumns).toHaveBeenCalledWith('metrics');
    expect(screen.getByText('LIMIT must be a non-negative integer.')).toBeInTheDocument();
  });

  it('runs query when clicking Run query button', async () => {
    const datasource = createMockDatasource();
    const onChange = jest.fn();
    const onRunQuery = jest.fn();

    render(
      <QueryEditor
        datasource={datasource}
        query={createQuery({ rawSql: 'SELECT 1' })}
        onChange={onChange}
        onRunQuery={onRunQuery}
      />
    );

    await waitFor(() => {
      expect(datasource.getTables).toHaveBeenCalledTimes(1);
    });
    fireEvent.click(screen.getByRole('button', { name: /run query/i }));
    expect(onRunQuery).toHaveBeenCalledTimes(1);
  });
});
