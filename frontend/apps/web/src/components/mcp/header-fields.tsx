import { KeyValueRows } from '@/components/branded'
import { PasswordInput } from '@/components/ui/password-input'
import { blankHeaderRow, type HeaderRow } from '@/calc/header-rows'

/** Header names and their write-only values. */
export function HeaderFields({ rows, onChange }: { rows: HeaderRow[]; onChange: (rows: HeaderRow[]) => void }) {
  return (
    <KeyValueRows
      rows={rows}
      onChange={onChange}
      makeRow={blankHeaderRow}
      addLabel="Add header"
      keyPlaceholder="Authorization"
      keyLabel="Header name"
      valueLabel="Value"
      removeLabel="Remove header"
      renderValue={(row, _, update) => (
        <PasswordInput
          autoComplete="off"
          aria-label={`Value of ${row.key || 'header'}`}
          value={row.value}
          onChange={(event) => update({ value: event.target.value })}
          className="w-full"
        />
      )}
    />
  )
}
