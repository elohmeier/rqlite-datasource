import { BuilderState, generateSQL, generateSQLWithValidation } from './sqlGenerator';

const baseState: BuilderState = {
  table: 'users',
  columns: [],
  whereClause: [],
  groupBy: [],
  orderBy: [],
  limit: '',
  offset: '',
};

const buildState = (overrides: Partial<BuilderState>): BuilderState => ({
  ...baseState,
  ...overrides,
});

describe('generateSQL', () => {
  it('escapes single quotes in WHERE values', () => {
    const sql = generateSQL(
      buildState({
        whereClause: [{ column: 'name', operator: '=', value: "O'Brien" }],
      })
    );

    expect(sql).toBe(`SELECT *
FROM "users"
WHERE "name" = 'O''Brien'`);
  });

  it('quotes safe identifiers and builds supported clauses', () => {
    const sql = generateSQL(
      buildState({
        table: 'sales',
        columns: [
          { name: 'region', aggregation: '' },
          { name: 'amount', aggregation: 'SUM' },
        ],
        whereClause: [{ column: 'customer', operator: 'LIKE', value: "O'Brien%" }],
        groupBy: ['region'],
        orderBy: [{ column: 'amount', direction: 'DESC' }],
        limit: ' 10 ',
        offset: '0',
      })
    );

    expect(sql).toBe(`SELECT "region", SUM("amount")
FROM "sales"
WHERE "customer" LIKE 'O''Brien%'
GROUP BY "region"
ORDER BY "amount" DESC
LIMIT 10
OFFSET 0`);
  });

  it('emits LIMIT -1 when OFFSET is set without LIMIT', () => {
    const sql = generateSQL(
      buildState({
        offset: '25',
      })
    );

    expect(sql).toBe(`SELECT *
FROM "users"
LIMIT -1
OFFSET 25`);
  });

  it('supports valid SQLite identifiers with hyphens, spaces, and embedded quotes', () => {
    const sql = generateSQL(
      buildState({
        table: 'user-metrics "v1"',
        columns: [{ name: 'cpu usage', aggregation: '' }],
      })
    );

    expect(sql).toBe(`SELECT "cpu usage"
FROM "user-metrics ""v1"""`);
  });

  it('quotes and escapes IN values as comma-separated literals and ignores empty items', () => {
    const sql = generateSQL(
      buildState({
        whereClause: [{ column: 'name', operator: 'IN', value: "O'Brien, , Smith," }],
      })
    );

    expect(sql).toBe(`SELECT *
FROM "users"
WHERE "name" IN ('O''Brien', 'Smith')`);
  });

  it('omits empty IN condition instead of emitting empty literal', () => {
    const sql = generateSQL(
      buildState({
        whereClause: [{ column: 'name', operator: 'IN', value: '  ,  ' }],
      })
    );

    expect(sql).toBe(`SELECT *
FROM "users"`);
  });

  it.each([
    ['table', { table: 'users;DROP' }],
    ['selected column', { columns: [{ name: 'name;DROP', aggregation: '' }] }],
    ['where column', { whereClause: [{ column: 'name;DROP', operator: '=', value: 'Ada' }] }],
    ['group by column', { groupBy: ['name;DROP'] }],
    ['order by column', { orderBy: [{ column: 'name;DROP', direction: 'ASC' }] }],
  ])('returns an empty query for an unsafe %s identifier', (_case, overrides) => {
    const result = generateSQLWithValidation(buildState(overrides as Partial<BuilderState>));
    expect(result.sql).toBe('');
    expect(result.error).toBeDefined();
  });

  it.each([
    ['aggregation', { columns: [{ name: 'amount', aggregation: 'SUM);DROP' }] }],
    ['where operator', { whereClause: [{ column: 'name', operator: '= 1 OR 1=1', value: 'Ada' }] }],
    ['order direction', { orderBy: [{ column: 'name', direction: 'ASC;DROP' }] }],
    ['limit', { limit: '1;DROP' }],
    ['offset', { offset: '1;DROP' }],
  ])('returns an empty query and validation error for an unsafe %s', (_case, overrides) => {
    const result = generateSQLWithValidation(buildState(overrides as Partial<BuilderState>));
    expect(result.sql).toBe('');
    expect(result.error).toBeDefined();
  });
});
