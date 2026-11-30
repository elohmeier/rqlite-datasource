import React from 'react';
import { Combobox, type ComboboxOption, InlineField, InlineFieldRow, IconButton } from '@grafana/ui';
import { ColumnSelection, ColumnInfo } from '../../types';

interface Props {
  availableColumns: ColumnInfo[];
  loading: boolean;
  value: ColumnSelection[];
  onChange: (columns: ColumnSelection[]) => void;
}

const aggregationOptions: Array<ComboboxOption<string>> = [
  { label: 'None', value: '' },
  { label: 'COUNT', value: 'COUNT' },
  { label: 'SUM', value: 'SUM' },
  { label: 'AVG', value: 'AVG' },
  { label: 'MIN', value: 'MIN' },
  { label: 'MAX', value: 'MAX' },
];

export function ColumnSelect({ availableColumns, loading, value, onChange }: Props) {
  const columnOptions: Array<ComboboxOption<string>> = availableColumns.map((c) => ({
    label: c.type ? `${c.name} (${c.type})` : c.name,
    value: c.name,
  }));

  const addColumn = (option: ComboboxOption<string>) => {
    if (option.value && !value.find((c) => c.name === option.value)) {
      onChange([...value, { name: option.value, aggregation: '' }]);
    }
  };

  const removeColumn = (idx: number) => {
    onChange(value.filter((_, i) => i !== idx));
  };

  const updateAggregation = (idx: number, agg: string) => {
    const updated = [...value];
    updated[idx] = { ...updated[idx], aggregation: agg };
    onChange(updated);
  };

  return (
    <>
      <InlineField label="Columns" labelWidth={12}>
        <Combobox
          options={columnOptions}
          onChange={addColumn}
          loading={loading}
          placeholder="Add column"
          width={30}
          value={null}
        />
      </InlineField>
      {value.map((col, idx) => (
        <InlineFieldRow key={col.name}>
          <InlineField label={col.name} labelWidth={12}>
            <Combobox
              options={aggregationOptions}
              value={col.aggregation}
              onChange={(option) => updateAggregation(idx, option.value)}
              width={15}
            />
          </InlineField>
          <IconButton name="trash-alt" tooltip="Remove column" onClick={() => removeColumn(idx)} />
        </InlineFieldRow>
      ))}
    </>
  );
}
