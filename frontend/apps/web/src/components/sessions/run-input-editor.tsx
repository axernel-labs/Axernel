import { EyebrowLabel } from '@/components/branded'
import { JsonEditor } from '@/components/shared/json-editor'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import type { InputMode, RunInputState } from '@/hooks/use-run-input'
import { InputFields } from './input-fields'

const MODES: SegmentedControlOption<InputMode>[] = [
  { value: 'fields', label: 'Fields' },
  { value: 'json', label: 'JSON' },
]

/**
 * Where a run's input is written: the agent's input schema as a form, with
 * the same input as JSON one switch away. A schema a form cannot say (or an
 * agent with none) is written as JSON only.
 */
export function RunInputEditor({ input, disabled }: { input: RunInputState; disabled: boolean }) {
  return (
    <section aria-label="Input" className="flex flex-col gap-3">
      <div className="flex min-h-8 items-center justify-between gap-3">
        <EyebrowLabel tone="muted">Input</EyebrowLabel>
        {input.fields && (
          <SegmentedControl size="sm" options={MODES} value={input.mode} onValueChange={input.switchTo} disabled={disabled} aria-label="Write the input as" />
        )}
      </div>
      {input.fields && input.mode === 'fields' ? (
        <InputFields fields={input.fields} values={input.values} errors={input.errors} onChange={input.change} disabled={disabled} />
      ) : (
        <JsonEditor label="Input JSON" {...input.json} className="min-h-[168px]" disabled={disabled} />
      )}
    </section>
  )
}
