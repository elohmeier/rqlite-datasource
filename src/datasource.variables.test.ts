import { VariableSupportType } from '@grafana/data';

import { DataSource } from './datasource';
import { DEFAULT_QUERY, RqliteQuery } from './types';

describe('DataSource variable support and query helpers', () => {
  const createDataSource = () => {
    const settings = {
      id: 1,
      uid: 'rqlite-test',
      type: 'g42-rqlite-datasource',
      name: 'Rqlite',
      url: 'http://localhost:4001',
      jsonData: {},
    };

    return new DataSource(settings as any);
  };

  it('registers datasource variable and annotation support', () => {
    const ds = createDataSource();

    expect(ds.variables).toBeDefined();
    expect(ds.variables?.getType()).toBe(VariableSupportType.Datasource);
    expect(ds.annotations).toEqual({});
  });

  it('exposes table defaults for variable queries', () => {
    const ds = createDataSource();
    const query = ds.variables?.getDefaultQuery?.();

    expect(query).toEqual({
      ...DEFAULT_QUERY,
      format: 'table',
    });
  });

  it('formats single and multi-value SQL template variables safely', () => {
    const ds = createDataSource();

    expect(ds.interpolateVariable("O'Brien", { multi: false })).toBe("O''Brien");
    expect(ds.interpolateVariable("O'Brien", { multi: true })).toBe("'O''Brien'");
    expect(ds.interpolateVariable(['web-1', "app'2"], { multi: true })).toBe("'web-1', 'app''2'");
    expect(ds.interpolateVariable(42, {})).toBe('42');
  });

  it('filters out empty or whitespace-only SQL queries', () => {
    const ds = createDataSource();

    expect(ds.filterQuery({ rawSql: '' } as RqliteQuery)).toBe(false);
    expect(ds.filterQuery({ rawSql: '   \n\t  ' } as RqliteQuery)).toBe(false);
    expect(ds.filterQuery({ rawSql: 'SELECT 1' } as RqliteQuery)).toBe(true);
  });
});
