import { useState } from 'react'
import type { CreateConfiguredModelRequest } from '@/api/configured-models'
import type { ModelProvider } from '@/api/model-providers'
import { FieldGrid, FieldShell } from '@/components/branded'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { configuredModelProblem, emptyConfiguredModelDraft, toCreateConfiguredModel, type ConfiguredModelDraft } from '@/calc/configured-model-draft'
import { DialogForm, DialogGroup } from '@/components/shared/dialog-form'
import { PricingFields } from './pricing-fields'

type TextField = 'modelId' | 'name' | 'contextWindowLimit' | 'maxOutputTokens' | 'defaultMaxOutputTokens'

/** A model on one of this organisation's own providers: platform providers
 *  take no new models from here. */
export function ConfiguredModelDialog({
  open,
  providers,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  providers: ModelProvider[]
  onOpenChange: (open: boolean) => void
  onSubmit: (input: CreateConfiguredModelRequest) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="form">
        <ConfiguredModelForm providers={providers} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  )
}

function ConfiguredModelForm({
  providers,
  onSubmit,
  onCancel,
}: {
  providers: ModelProvider[]
  onSubmit: (input: CreateConfiguredModelRequest) => Promise<void>
  onCancel: () => void
}) {
  const [draft, setDraft] = useState<ConfiguredModelDraft>(() => ({ ...emptyConfiguredModelDraft(), providerId: providers.length === 1 ? providers[0].id : '' }))
  const text = (field: TextField) => ({
    value: draft[field],
    onChange: (event: { target: { value: string } }) => setDraft({ ...draft, [field]: event.target.value }),
  })

  return (
    <DialogForm
      title="New model"
      submitLabel="Add model"
      problem={configuredModelProblem(draft)}
      onSubmit={() => onSubmit(toCreateConfiguredModel(draft))}
      onCancel={onCancel}
    >
      <FieldShell label="Model provider" htmlFor="configured-model-provider" required>
        {providers.length === 0 ? (
          <p className="text-body text-fg-muted">Add a model provider to this organisation first.</p>
        ) : (
          <Select value={draft.providerId} onValueChange={(providerId) => setDraft({ ...draft, providerId })}>
            <SelectTrigger id="configured-model-provider">
              <SelectValue placeholder="Choose one" />
            </SelectTrigger>
            <SelectContent>
              {providers.map((provider) => (
                <SelectItem key={provider.id} value={provider.id}>
                  {provider.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
      </FieldShell>
      <FieldShell label="Model ID" htmlFor="configured-model-id" required hint="Enter the exact ID from the provider.">
        <Input id="configured-model-id" className="font-mono" placeholder="deepseek/deepseek-v4.1-flash" {...text('modelId')} />
      </FieldShell>
      <FieldShell label="Name" htmlFor="configured-model-name" required hint="Shown in the agent editor.">
        <Input id="configured-model-name" placeholder="deepseek-v4.1-flash" {...text('name')} />
      </FieldShell>
      <DialogGroup label="Limits">
        <FieldGrid>
          <FieldShell span={1} label="Context window" htmlFor="configured-model-context" required hint="Tokens">
            <Input id="configured-model-context" inputMode="numeric" className="font-mono tabular-nums" placeholder="128000" {...text('contextWindowLimit')} />
          </FieldShell>
          <FieldShell span={1} label="Maximum output tokens" htmlFor="configured-model-max-output" hint="Per request. Agents can’t exceed this limit.">
            <Input id="configured-model-max-output" inputMode="numeric" className="font-mono tabular-nums" placeholder="8192" {...text('maxOutputTokens')} />
          </FieldShell>
          <FieldShell span={1} label="Default output tokens" htmlFor="configured-model-default-output" hint="Used when the agent leaves the limit blank.">
            <Input id="configured-model-default-output" inputMode="numeric" className="font-mono tabular-nums" placeholder="4096" {...text('defaultMaxOutputTokens')} />
          </FieldShell>
        </FieldGrid>
        <div className="flex items-center gap-6">
          <Label className="flex items-center gap-2 text-body">
            <Checkbox checked={draft.toolCalling} onCheckedChange={(toolCalling) => setDraft({ ...draft, toolCalling })} />
            Calls tools
          </Label>
          <Label className="flex items-center gap-2 text-body">
            <Checkbox checked={draft.streaming} onCheckedChange={(streaming) => setDraft({ ...draft, streaming })} />
            Streams responses
          </Label>
        </div>
      </DialogGroup>
      <DialogGroup label="Pricing" description="US dollars per million tokens. A blank cache read is charged at the input price.">
        <PricingFields value={draft.pricing} onChange={(pricing) => setDraft({ ...draft, pricing })} />
      </DialogGroup>
    </DialogForm>
  )
}
