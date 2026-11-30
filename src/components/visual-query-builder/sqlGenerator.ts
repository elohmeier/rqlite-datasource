import { ColumnSelection, WhereCondition, OrderByClause } from '../../types';

export interface BuilderState {
  table: string;
  columns: ColumnSelection[];
  whereClause: WhereCondition[];
  groupBy: string[];
  orderBy: OrderByClause[];
  limit: string;
  offset: string;
}

export interface GeneratedSQLResult {
  sql: string;
  error?: string;
}

const aggregateFunctions = new Set(['COUNT', 'SUM', 'AVG', 'MIN', 'MAX']);
const operators = new Set(['=', '!=', '<', '>', '<=', '>=', 'LIKE', 'IN', 'IS NULL', 'IS NOT NULL']);
const noValueOperators = new Set(['IS NULL', 'IS NOT NULL']);
const orderDirections = new Set(['ASC', 'DESC']);
const nonNegativeIntegerPattern = /^\d+$/;

export function generateSQL(state: BuilderState): string {
  return generateSQLWithValidation(state).sql;
}

export function generateSQLWithValidation(state: BuilderState): GeneratedSQLResult {
  if (!state.table) {
    return { sql: '' };
  }
  const table = quoteSafeIdentifier(state.table);
  if (!table) {
    return { sql: '', error: 'Invalid table name.' };
  }

  const parts: string[] = [];

  // SELECT
  const selectCols = buildSelectColumns(state.columns);
  if (!selectCols) {
    return { sql: '', error: 'Invalid column selection or aggregation.' };
  }
  parts.push(`SELECT ${selectCols}`);

  // FROM
  parts.push(`FROM ${table}`);

  // WHERE
  const whereStr = buildWhere(state.whereClause);
  if (whereStr === null) {
    return { sql: '', error: 'Invalid WHERE condition.' };
  }
  if (whereStr) {
    parts.push(`WHERE ${whereStr}`);
  }

  // GROUP BY
  if (state.groupBy.length > 0) {
    const groupBy = buildIdentifierList(state.groupBy);
    if (!groupBy) {
      return { sql: '', error: 'Invalid GROUP BY column.' };
    }
    parts.push(`GROUP BY ${groupBy}`);
  }

  // ORDER BY
  const orderByStr = buildOrderBy(state.orderBy);
  if (orderByStr === null) {
    return { sql: '', error: 'Invalid ORDER BY clause.' };
  }
  if (orderByStr) {
    parts.push(`ORDER BY ${orderByStr}`);
  }

  // LIMIT & OFFSET
  const hasLimit = Boolean(state.limit.trim());
  const hasOffset = Boolean(state.offset.trim());
  let limitValue: string | null = null;
  let offsetValue: string | null = null;

  if (hasLimit) {
    limitValue = buildNonNegativeInteger(state.limit);
    if (!limitValue) {
      return { sql: '', error: 'LIMIT must be a non-negative integer.' };
    }
  }

  if (hasOffset) {
    offsetValue = buildNonNegativeInteger(state.offset);
    if (!offsetValue) {
      return { sql: '', error: 'OFFSET must be a non-negative integer.' };
    }
  }

  if (limitValue) {
    parts.push(`LIMIT ${limitValue}`);
  } else if (offsetValue) {
    // SQLite requires LIMIT before OFFSET; LIMIT -1 means unlimited rows
    parts.push('LIMIT -1');
  }

  if (offsetValue) {
    parts.push(`OFFSET ${offsetValue}`);
  }

  return { sql: parts.join('\n') };
}

function buildSelectColumns(columns: ColumnSelection[]): string | null {
  if (columns.length === 0) {
    return '*';
  }

  const parts: string[] = [];

  for (const col of columns) {
    const column = quoteSafeIdentifier(col.name);
    if (!column) {
      return null;
    }

    if (col.aggregation) {
      const aggregation = col.aggregation.trim().toUpperCase();
      if (!aggregateFunctions.has(aggregation)) {
        return null;
      }
      parts.push(`${aggregation}(${column})`);
      continue;
    }

    parts.push(column);
  }

  return parts.join(', ');
}

function buildWhere(conditions: WhereCondition[]): string | null {
  const parts: string[] = [];

  for (const condition of conditions) {
    if (!condition.column || !condition.operator) {
      continue;
    }

    const column = quoteSafeIdentifier(condition.column);
    const operator = normalizeOperator(condition.operator);
    if (!column || !operator) {
      return null;
    }

    if (noValueOperators.has(operator)) {
      parts.push(`${column} ${operator}`);
      continue;
    }

    if (operator === 'IN') {
      const inValues = buildInValues(condition.value ?? '');
      if (!inValues) {
        continue;
      }
      parts.push(`${column} IN (${inValues})`);
      continue;
    }

    parts.push(`${column} ${operator} ${quoteStringLiteral(condition.value ?? '')}`);
  }

  return parts.join(' AND ');
}

function buildOrderBy(orderBy: OrderByClause[]): string | null {
  const parts: string[] = [];

  for (const order of orderBy) {
    if (!order.column) {
      continue;
    }

    const column = quoteSafeIdentifier(order.column);
    const direction = (order.direction || 'ASC').trim().toUpperCase();
    if (!column || !orderDirections.has(direction)) {
      return null;
    }

    parts.push(`${column} ${direction}`);
  }

  return parts.join(', ');
}

function buildIdentifierList(identifiers: string[]): string | null {
  const parts: string[] = [];

  for (const identifier of identifiers) {
    const quoted = quoteSafeIdentifier(identifier);
    if (!quoted) {
      return null;
    }
    parts.push(quoted);
  }

  return parts.join(', ');
}

function normalizeOperator(operator: string): string | null {
  const normalized = operator.trim().toUpperCase();
  return operators.has(normalized) ? normalized : null;
}

function buildNonNegativeInteger(value: string): string | null {
  const normalized = value.trim();
  return nonNegativeIntegerPattern.test(normalized) ? normalized : null;
}

function buildInValues(value: string): string {
  return value
    .split(',')
    .map((item) => item.trim())
    .filter((item) => item.length > 0)
    .map((item) => quoteStringLiteral(item))
    .join(', ');
}

function isSafeIdentifier(identifier: string): boolean {
  if (!identifier || identifier.length > 256) {
    return false;
  }
  for (let i = 0; i < identifier.length; i++) {
    const code = identifier.charCodeAt(i);
    if (code < 0x20 || code === 0x7f || identifier[i] === ';') {
      return false;
    }
  }
  return true;
}

function quoteSafeIdentifier(identifier: string): string | null {
  if (!isSafeIdentifier(identifier)) {
    return null;
  }
  return `"${identifier.replace(/"/g, '""')}"`;
}

function quoteStringLiteral(value: string): string {
  return `'${value.replace(/'/g, "''")}'`;
}
