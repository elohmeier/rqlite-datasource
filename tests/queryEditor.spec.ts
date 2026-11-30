import { test, expect } from '@grafana/plugin-e2e';

test('smoke: should render query editor', async ({ panelEditPage, readProvisionedDataSource }) => {
  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);
  await expect(panelEditPage.getQueryEditorRow('A').getByText('Mode')).toBeVisible();
  await expect(panelEditPage.getQueryEditorRow('A').getByText('Time columns')).toBeVisible();
  await expect(panelEditPage.getQueryEditorRow('A').getByRole('button', { name: /run query/i })).toBeVisible();
});

test('should execute a SQL query and return table data', async ({ panelEditPage, readProvisionedDataSource, page }) => {
  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);
  await panelEditPage.setVisualization('Table');

  const queryRow = panelEditPage.getQueryEditorRow('A');
  const editor = queryRow.locator('.monaco-editor').first();
  await expect(editor).toBeVisible();
  await editor.click();
  await page.keyboard.type('SELECT 42 AS answer');

  await expect(panelEditPage.refreshPanel()).toBeOK();
  await expect(panelEditPage.panel.fieldNames).toContainText(['answer']);
  await expect(panelEditPage.panel.data).toContainText(['42']);
});
