import React, { ChangeEvent } from 'react';
import {
  AdvancedHttpSettings,
  Auth,
  ConfigSection,
  ConfigSubSection,
  ConnectionSettings,
  convertLegacyAuthProps,
} from '@grafana/plugin-ui';
import { DataSourcePluginOptionsEditorProps } from '@grafana/data';
import { Combobox, type ComboboxOption, Divider, InlineField, InlineSwitch, Input, Stack } from '@grafana/ui';
import { RqliteDataSourceOptions } from '../types';

interface Props extends DataSourcePluginOptionsEditorProps<RqliteDataSourceOptions> {}

const consistencyOptions: Array<ComboboxOption<string>> = [
  { label: 'Weak (default)', value: 'weak', description: 'Reads from leader; fast and recommended for most use cases' },
  { label: 'Auto', value: 'auto', description: 'Uses None on read replicas and Weak on voting nodes' },
  { label: 'None', value: 'none', description: 'Reads local node directly without leader check; fastest, may be stale' },
  { label: 'Linearizable', value: 'linearizable', description: 'Confirms leadership with quorum before reading' },
  { label: 'Strong (testing only)', value: 'strong', description: 'Routes read through Raft log; slow, not recommended for production' },
];

export function ConfigEditor(props: Props) {
  const { onOptionsChange, options } = props;
  const { jsonData } = options;

  const consistencyLevel = jsonData.consistencyLevel || 'weak';
  const showFreshness = consistencyLevel === 'none' || consistencyLevel === 'auto';

  // Preserve compatibility with older configs that stored a duration string in jsonData.timeout
  const legacyStringTimeout = typeof jsonData.timeout === 'string' ? jsonData.timeout : '';
  const queryTimeoutValue = jsonData.queryTimeout ?? legacyStringTimeout;

  // Ensure AdvancedHttpSettings only receives a numeric timeout
  const httpConfig =
    typeof jsonData.timeout === 'string'
      ? {
          ...options,
          jsonData: {
            ...jsonData,
            timeout: undefined,
          },
        }
      : options;

  const onConsistencyChange = (option: ComboboxOption<string>) => {
    const nextLevel = option.value;
    const supportsFreshness = nextLevel === 'none' || nextLevel === 'auto';
    onOptionsChange({
      ...options,
      jsonData: {
        ...jsonData,
        consistencyLevel: nextLevel,
        ...(supportsFreshness ? {} : { freshness: '', freshnessStrict: false }),
      },
    });
  };

  const onQueryTimeoutChange = (event: ChangeEvent<HTMLInputElement>) => {
    const nextJsonData: RqliteDataSourceOptions = {
      ...jsonData,
      queryTimeout: event.target.value,
    };
    if (typeof jsonData.timeout === 'string') {
      delete nextJsonData.timeout;
    }
    onOptionsChange({
      ...options,
      jsonData: nextJsonData,
    });
  };

  const onFreshnessChange = (event: ChangeEvent<HTMLInputElement>) => {
    const value = event.target.value;
    onOptionsChange({
      ...options,
      jsonData: {
        ...jsonData,
        freshness: value,
        freshnessStrict: value.trim() ? jsonData.freshnessStrict : false,
      },
    });
  };

  const onFreshnessStrictChange = (event: ChangeEvent<HTMLInputElement>) => {
    onOptionsChange({
      ...options,
      jsonData: {
        ...jsonData,
        freshnessStrict: event.currentTarget.checked,
      },
    });
  };

  return (
    <>
      <ConnectionSettings config={options} onChange={onOptionsChange} urlPlaceholder="http://localhost:4001" />

      <Divider spacing={4} />
      <Auth
        {...convertLegacyAuthProps({
          config: options,
          onChange: onOptionsChange,
        })}
      />

      <Divider spacing={4} />
      <ConfigSection
        title="Additional settings"
        description="Additional settings are optional settings that can be configured for more control over your data source."
        isCollapsible={true}
        isInitiallyOpen={false}
      >
        <Stack gap={5} direction="column">
          <AdvancedHttpSettings config={httpConfig} onChange={onOptionsChange} />

          <ConfigSubSection title="rqlite Settings">
            <InlineField label="Consistency Level" labelWidth={20} tooltip="Read consistency level for rqlite queries">
              <Combobox
                options={consistencyOptions}
                value={consistencyLevel}
                onChange={onConsistencyChange}
                width={30}
              />
            </InlineField>
            <InlineField
              label="Query Timeout"
              labelWidth={20}
              tooltip="Per-statement SQLite query timeout sent to rqlite as db_timeout (e.g. 10s, 30s)"
            >
              <Input
                value={queryTimeoutValue}
                onChange={onQueryTimeoutChange}
                placeholder="10s"
                width={30}
              />
            </InlineField>
            {showFreshness && (
              <>
                <InlineField
                  label="Freshness"
                  labelWidth={20}
                  tooltip="Reject stale reads if the node has been disconnected from the leader longer than this duration (e.g. 1s, 5s)"
                >
                  <Input
                    value={jsonData.freshness || ''}
                    onChange={onFreshnessChange}
                    placeholder="1s"
                    width={30}
                  />
                </InlineField>
                <InlineField
                  label="Strict Freshness"
                  labelWidth={20}
                  tooltip="Also verify that the last applied Raft log timestamp is within the Freshness duration (requires Freshness)"
                  disabled={!jsonData.freshness?.trim()}
                >
                  <InlineSwitch
                    value={Boolean(jsonData.freshnessStrict)}
                    onChange={onFreshnessStrictChange}
                    disabled={!jsonData.freshness?.trim()}
                  />
                </InlineField>
              </>
            )}
          </ConfigSubSection>
        </Stack>
      </ConfigSection>
    </>
  );
}
