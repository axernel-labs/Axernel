import type { ConfiguredModel } from '@/api/configured-models'
import type { AgentDraft, AgentDraftProblems } from '@/calc/agent-draft'
import { FieldShell } from '@/components/branded'
import { OpenInTab } from '@/components/shared/open-in-tab'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { organisationSettingsPath } from '@/lib/routes'

/** What every view of the form edits: one draft, its problems, and which
 *  fields have been left so far. */
export type AgentFields = {
  draft: AgentDraft
  patch: (change: Partial<AgentDraft>) => void
  problems: AgentDraftProblems
  /** The platform's own refusal of the name. */
  nameError?: string
  touched: { name?: boolean; instructions?: boolean }
  onTouch: (field: 'name' | 'instructions') => void
  /** Rows in Basics that a schema cannot hold, such as two fields with one name. */
  onSchemaRowsProblem: (side: SchemaSide, problem: string | undefined) => void
  disabled: boolean
}

export type SchemaSide = 'input' | 'output'

export function NameField({ draft, patch, problems, nameError, touched, onTouch, disabled, span }: AgentFields & { span?: 1 | 2 }) {
  return (
    <FieldShell span={span} label="Name" htmlFor="agent-name" required error={nameError ?? (touched.name ? problems.name : undefined)}>
      <Input id="agent-name" placeholder="release-notes" value={draft.name} onChange={(event) => patch({ name: event.target.value })} onBlur={() => onTouch('name')} disabled={disabled} />
    </FieldShell>
  )
}

export function ModelField({ draft, patch, disabled, models, span }: AgentFields & { models: ConfiguredModel[]; span?: 1 | 2 }) {
  return (
    <FieldShell span={span} label="Model" htmlFor="agent-model" required hint={models.length === 0 && 'Ask an organisation admin to add a model in Organisation settings.'}>
      <div className="flex items-center gap-2">
        <Select value={draft.configuredModelId} onValueChange={(configuredModelId) => patch({ configuredModelId })} disabled={disabled}>
          <SelectTrigger id="agent-model" className="min-w-0 flex-1">
            <SelectValue placeholder="Choose a model" />
          </SelectTrigger>
          <SelectContent>
            {models.map((model) => (
              <SelectItem key={model.id} value={model.id}>
                {model.name}
                <span className="font-mono text-fg-muted">{model.modelId}</span>
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {/* Configured models have a list and no page of their own. */}
        <OpenInTab to={organisationSettingsPath('models')} label="Open models" />
      </div>
    </FieldShell>
  )
}

export function LimitFields({ draft, patch, problems, disabled }: AgentFields) {
  return (
    <>
      <FieldShell span={1} label="Step limit" htmlFor="agent-max-steps" required error={problems.maxSteps} hint="Maximum model calls per run.">
        <Input
          id="agent-max-steps"
          type="number"
          min={1}
          // A cleared field is 0 in the draft; shown blank, it can be emptied and retyped.
          value={draft.maxSteps || ''}
          onChange={(event) => patch({ maxSteps: Number(event.target.value) })}
          disabled={disabled}
          aria-invalid={Boolean(problems.maxSteps)}
        />
      </FieldShell>
      <FieldShell span={1} label="Time limit, minutes" htmlFor="agent-timeout" required error={problems.timeoutMinutes}>
        <Input
          id="agent-timeout"
          type="number"
          min={1}
          value={draft.timeoutMinutes || ''}
          onChange={(event) => patch({ timeoutMinutes: Number(event.target.value) })}
          disabled={disabled}
          aria-invalid={Boolean(problems.timeoutMinutes)}
        />
      </FieldShell>
    </>
  )
}

export function MaxOutputTokensField({ draft, patch, problems, disabled, models }: AgentFields & { models: ConfiguredModel[] }) {
  const defaultTokens = models.find((model) => model.id === draft.configuredModelId)?.spec.defaultMaxOutputTokens
  return (
    <FieldShell span={1} label="Max output tokens" htmlFor="agent-max-output-tokens" error={problems.maxOutputTokens} hint={defaultTokens ? `Leave blank to use the model default of ${defaultTokens.toLocaleString('en-US')} per request.` : 'Leave blank to use the default per request.'}>
      <Input
        id="agent-max-output-tokens"
        inputMode="numeric"
        value={draft.maxOutputTokensText}
        onChange={(event) => patch({ maxOutputTokensText: event.target.value })}
        disabled={disabled}
      />
    </FieldShell>
  )
}
