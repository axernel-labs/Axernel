import { useEffect, useState } from 'react'
import { Plus, X } from 'lucide-react'
import { NEW_SIMPLE_FIELD, SIMPLE_TYPE_LABEL, simpleFields, withSimpleFields, type SimpleField, type SimpleType } from '@/calc/simple-schema'
import { firstDuplicate } from '@/calc/form-rules'
import { AlertBanner, FieldError } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useRowKeys } from '@/lib/use-row-keys'

const BARE = 'w-full min-w-0 rounded-sm bg-transparent outline-none placeholder:text-fg-muted focus-ring-edge'

/**
 * A schema as rows of name, type and meaning. It edits the schema's own text,
 * so Advanced shows the same thing; a schema rows cannot say is left alone and
 * opened there instead.
 */
export function SchemaFieldsEditor({
  text,
  onChange,
  blankWhenEmpty,
  onOpenAdvanced,
  onProblemChange,
  disabled,
}: {
  text: string
  onChange: (text: string) => void
  /** No rows means no schema at all, rather than one that says nothing. */
  blankWhenEmpty: boolean
  onOpenAdvanced: () => void
  /** What the rows hold that the schema cannot: told so the form holds its save. Pass a stable function. */
  onProblemChange: (problem: string | undefined) => void
  disabled: boolean
}) {
  // A row with no name is not in the schema, so the rows as typed are kept
  // beside the text they wrote. Text from anywhere else wins.
  const [typed, setTyped] = useState<{ text: string; fields: SimpleField[] } | null>(null)
  const fields = typed?.text === text ? typed.fields : simpleFields(text)
  const rowKeys = useRowKeys(fields?.length ?? 0)
  const named = fields?.map(({ name }) => name.trim()).filter(Boolean) ?? []
  const repeated = firstDuplicate(named)
  const unnamed = fields?.some((field) => !field.name.trim() && field.description.trim())
  const problem = repeated ? `Two fields are called ${repeated}. Rename one.` : unnamed ? 'A field has a description but no name. Name it or remove it.' : undefined

  useEffect(() => onProblemChange(problem), [problem, onProblemChange])
  useEffect(() => () => onProblemChange(undefined), [onProblemChange])

  if (!fields) {
    return (
      <AlertBanner tone="info" action={{ label: 'Open in Advanced', onClick: onOpenAdvanced }}>
        This schema has parts these rows cannot show. They are kept as they are.
      </AlertBanner>
    )
  }

  function write(next: SimpleField[]) {
    const nextText = next.length === 0 && blankWhenEmpty ? '' : withSimpleFields(text, next)
    setTyped({ text: nextText, fields: next })
    onChange(nextText)
  }
  const patch = (index: number, change: Partial<SimpleField>) => write(fields.map((field, at) => (at === index ? { ...field, ...change } : field)))

  return (
    <div className="flex flex-col gap-1">
      <div className="overflow-hidden rounded-lg border border-border">
        {fields.map((field, index) => {
          const label = field.name || `field ${index + 1}`
          return (
            <div key={rowKeys.keys[index]} className="border-b border-border-subtle py-2 pl-3 pr-2">
              <div className="grid grid-cols-[minmax(0,1fr)_124px_auto_32px] items-center gap-2">
                <input
                  aria-label={`Name of ${label}`}
                  placeholder="field_name"
                  value={field.name}
                  onChange={(event) => patch(index, { name: event.target.value })}
                  disabled={disabled}
                  className={`${BARE} font-mono text-body font-medium`}
                />
                <Select value={field.type} onValueChange={(type) => patch(index, { type: type as SimpleType })} disabled={disabled}>
                  <SelectTrigger aria-label={`Type of ${label}`} size="sm">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(SIMPLE_TYPE_LABEL).map(([type, word]) => (
                      <SelectItem key={type} value={type}>
                        {word}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <label className="flex items-center gap-1.5 text-meta text-fg-muted">
                  <Checkbox checked={field.required} onCheckedChange={(required) => patch(index, { required: required === true })} disabled={disabled} />
                  Required
                </label>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  aria-label={`Remove ${label}`}
                  disabled={disabled}
                  onClick={() => {
                    rowKeys.removed(index)
                    write(fields.filter((_, at) => at !== index))
                  }}
                >
                  <X />
                </Button>
              </div>
              <input
                aria-label={`What ${label} means`}
                placeholder="Describe it, so the agent knows what it means"
                value={field.description}
                onChange={(event) => patch(index, { description: event.target.value })}
                disabled={disabled}
                className={`${BARE} text-meta text-fg-muted`}
              />
            </div>
          )
        })}
        <button type="button" disabled={disabled} onClick={() => write([...fields, NEW_SIMPLE_FIELD])} className="focus-ring-inset flex min-h-10 w-full items-center gap-2 px-3 text-body font-medium text-fg-muted hover:bg-[var(--wash-hover)] hover:text-foreground">
          <Plus aria-hidden className="size-4" />
          Add a field
        </button>
      </div>
      <FieldError>{problem}</FieldError>
    </div>
  )
}
