import React from 'react';
import { Combobox, type ComboboxOption, InlineField } from '@grafana/ui';

interface Props {
  tables: string[];
  loading: boolean;
  value: string;
  onChange: (table: string) => void;
}

export function TableSelect({ tables, loading, value, onChange }: Props) {
  const options: Array<ComboboxOption<string>> = tables.map((t) => ({ label: t, value: t }));

  return (
    <InlineField label="Table" labelWidth={12}>
      <Combobox
        options={options}
        value={value || null}
        onChange={(option) => onChange(option?.value || '')}
        loading={loading}
        placeholder="Select table"
        width={30}
        isClearable
      />
    </InlineField>
  );
}
