import React from 'react';
import { MultiCombobox, type ComboboxOption, InlineField } from '@grafana/ui';
import { ColumnInfo } from '../../types';

interface Props {
  availableColumns: ColumnInfo[];
  loading: boolean;
  value: string[];
  onChange: (groupBy: string[]) => void;
}

export function GroupBySelect({ availableColumns, loading, value, onChange }: Props) {
  const columnOptions: Array<ComboboxOption<string>> = availableColumns.map((c) => ({
    label: c.name,
    value: c.name,
  }));

  const onSelectionChange = (items: Array<ComboboxOption<string>>) => {
    onChange(items.map((item) => item.value));
  };

  return (
    <InlineField label="GROUP BY" labelWidth={12}>
      <MultiCombobox
        options={columnOptions}
        value={value}
        onChange={onSelectionChange}
        loading={loading}
        placeholder="Select columns"
        width={30}
      />
    </InlineField>
  );
}
