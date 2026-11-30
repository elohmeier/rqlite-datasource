import { DataSourceInstanceSettings, CoreApp, ScopedVars } from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';

import { RqliteQuery, RqliteDataSourceOptions, DEFAULT_QUERY, ColumnInfo } from './types';
import { RqliteVariableSupport } from './variables';

interface VariableOptions {
  multi?: boolean;
  includeAll?: boolean;
}

function quoteSqlLiteral(value: string): string {
  return `'${value.replace(/'/g, "''")}'`;
}

export class DataSource extends DataSourceWithBackend<RqliteQuery, RqliteDataSourceOptions> {
  constructor(instanceSettings: DataSourceInstanceSettings<RqliteDataSourceOptions>) {
    super(instanceSettings);
    this.variables = new RqliteVariableSupport();
    this.annotations = {};
  }

  getDefaultQuery(_: CoreApp): Partial<RqliteQuery> {
    return DEFAULT_QUERY;
  }

  interpolateVariable = (value: string | string[] | number, variable: VariableOptions): string => {
    if (typeof value === 'string') {
      if (variable.multi || variable.includeAll) {
        return quoteSqlLiteral(value);
      }
      return value.replace(/'/g, "''");
    }

    if (typeof value === 'number') {
      return String(value);
    }

    if (Array.isArray(value)) {
      return value.map((v) => quoteSqlLiteral(String(v))).join(', ');
    }

    return String(value);
  };

  applyTemplateVariables(query: RqliteQuery, scopedVars: ScopedVars) {
    return {
      ...query,
      rawSql: getTemplateSrv().replace(query.rawSql, scopedVars, this.interpolateVariable),
    };
  }

  filterQuery(query: RqliteQuery): boolean {
    return Boolean(query.rawSql?.trim());
  }

  async getTables(): Promise<string[]> {
    return this.getResource('/tables');
  }

  async getColumns(table: string): Promise<ColumnInfo[]> {
    return this.getResource('/columns', { table });
  }
}
