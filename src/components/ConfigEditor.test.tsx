import React from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import { DataSourceSettings } from '@grafana/data';

import { ConfigEditor } from './ConfigEditor';
import { RqliteDataSourceOptions } from '../types';

function createOptions(jsonData: RqliteDataSourceOptions = {}): DataSourceSettings<RqliteDataSourceOptions> {
  return {
    id: 1,
    uid: 'rqlite-1',
    orgId: 1,
    name: 'rqlite',
    type: 'g42-rqlite-datasource',
    typeName: 'rqlite',
    typeLogoUrl: '',
    access: 'proxy',
    url: 'http://localhost:4001',
    user: '',
    database: '',
    basicAuth: false,
    basicAuthUser: '',
    withCredentials: false,
    isDefault: false,
    jsonData,
    secureJsonFields: {},
    version: 1,
    readOnly: false,
  };
}

describe('ConfigEditor', () => {
  it('stores query timeout under queryTimeout without colliding with numeric HTTP timeout', () => {
    const onOptionsChange = jest.fn();
    render(
      <ConfigEditor
        options={createOptions({ consistencyLevel: 'weak', timeout: 30, queryTimeout: '10s' })}
        onOptionsChange={onOptionsChange}
      />
    );

    // Open Additional settings section
    fireEvent.click(screen.getByRole('button', { name: 'Expand section Additional settings' }));

    const queryTimeoutInput = screen.getByPlaceholderText('10s') as HTMLInputElement;
    expect(queryTimeoutInput.value).toBe('10s');

    fireEvent.change(queryTimeoutInput, { target: { value: '20s' } });

    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({
        jsonData: expect.objectContaining({
          timeout: 30,
          queryTimeout: '20s',
        }),
      })
    );
  });

  it('migrates legacy string jsonData.timeout when edited via Query Timeout', () => {
    const onOptionsChange = jest.fn();
    render(
      <ConfigEditor
        options={createOptions({ consistencyLevel: 'weak', timeout: '10s' as unknown as number })}
        onOptionsChange={onOptionsChange}
      />
    );

    fireEvent.click(screen.getByRole('button', { name: 'Expand section Additional settings' }));

    const queryTimeoutInput = screen.getByPlaceholderText('10s') as HTMLInputElement;
    expect(queryTimeoutInput.value).toBe('10s');

    fireEvent.change(queryTimeoutInput, { target: { value: '15s' } });

    const updated = onOptionsChange.mock.calls[0][0];
    expect(updated.jsonData.queryTimeout).toBe('15s');
    expect(updated.jsonData.timeout).toBeUndefined();
  });

  it('shows freshness controls for none and auto consistency levels', () => {
    const onOptionsChange = jest.fn();
    render(
      <ConfigEditor
        options={createOptions({ consistencyLevel: 'auto', freshness: '2s', freshnessStrict: true })}
        onOptionsChange={onOptionsChange}
      />
    );

    fireEvent.click(screen.getByRole('button', { name: 'Expand section Additional settings' }));

    const freshnessInput = screen.getByPlaceholderText('1s') as HTMLInputElement;
    expect(freshnessInput.value).toBe('2s');
  });
});
