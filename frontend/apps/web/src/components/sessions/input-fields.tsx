import type { FormField, FormValues } from '@/calc/schema-form'
import { FieldShell } from '@/components/branded'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'

function optionLabel(option: unknown): string {
  return typeof option === 'string' ? option : JSON.stringify(option)
}

function Control({ field, value, onChange, disabled, invalid }: { field: FormField; value: string | boolean; onChange: (value: string | boolean) => void; disabled: boolean; invalid: boolean }) {
  const id = `run-input-${field.name}`
  switch (field.kind) {
    case 'boolean':
      return (
        <label htmlFor={id} className="flex h-8 items-center gap-2 text-body text-foreground">
          <Checkbox id={id} checked={value === true} onCheckedChange={(checked) => onChange(checked === true)} disabled={disabled} />
          {field.label}
        </label>
      )
    case 'choice':
      return (
        <Select value={String(value)} onValueChange={onChange} disabled={disabled}>
          <SelectTrigger id={id} aria-invalid={invalid} className="w-full">
            <SelectValue placeholder="Choose one" />
          </SelectTrigger>
          <SelectContent>
            {field.options.map((option, index) => (
              <SelectItem key={index} value={String(index)}>
                {optionLabel(option)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      )
    case 'number':
      return <Input id={id} inputMode={field.integer ? 'numeric' : 'decimal'} value={String(value)} onChange={(event) => onChange(event.target.value)} disabled={disabled} aria-invalid={invalid} />
    case 'text':
      return field.multiline ? (
        <Textarea id={id} rows={3} value={String(value)} onChange={(event) => onChange(event.target.value)} disabled={disabled} aria-invalid={invalid} />
      ) : (
        <Input id={id} value={String(value)} onChange={(event) => onChange(event.target.value)} disabled={disabled} aria-invalid={invalid} />
      )
  }
}

/** The input schema's properties as fields, one a property: text, a number, a
 *  checkbox or a choice of the schema's own values. */
export function InputFields({
  fields,
  values,
  errors,
  onChange,
  disabled,
}: {
  fields: FormField[]
  values: FormValues
  errors: Record<string, string>
  onChange: (values: FormValues) => void
  disabled: boolean
}) {
  return (
    <div className="flex flex-col gap-4">
      {fields.map((field) => {
        const control = (
          <Control
            field={field}
            value={values[field.name] ?? ''}
            onChange={(value) => onChange({ ...values, [field.name]: value })}
            disabled={disabled}
            invalid={Boolean(errors[field.name])}
          />
        )
        // A checkbox carries its own label beside it, so it takes no label row.
        if (field.kind === 'boolean') {
          return (
            <div key={field.name} className="flex flex-col gap-1">
              {control}
              {field.description && <p className="text-meta text-fg-muted">{field.description}</p>}
            </div>
          )
        }
        return (
          <FieldShell key={field.name} label={field.label} htmlFor={`run-input-${field.name}`} required={field.required} hint={field.description} error={errors[field.name]}>
            {control}
          </FieldShell>
        )
      })}
    </div>
  )
}
