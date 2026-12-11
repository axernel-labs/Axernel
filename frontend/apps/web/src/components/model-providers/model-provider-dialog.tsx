import { useState } from 'react'
import { ModelAPIFormat } from '@/api/contract'
import type { ModelProvider } from '@/api/model-providers'
import { DetailList, DetailRow, FieldShell } from '@/components/branded'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { PasswordInput } from '@/components/ui/password-input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { emptyModelProviderDraft, modelProviderProblem, type ModelProviderDraft } from '@/calc/model-provider-draft'
import { DialogForm } from '@/components/shared/dialog-form'
import { API_FORMAT_LABEL } from './labels'

const NAME_ID = 'model-provider-name'
const FORMAT_ID = 'model-provider-format'
const BASE_URL_ID = 'model-provider-base-url'
const API_KEY_ID = 'model-provider-api-key'

/** New, or an existing one's name and key. The base URL and API format are
 *  fixed once created, so an edit shows them as values. */
export function ModelProviderDialog({
  open,
  provider,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  provider?: ModelProvider
  onOpenChange: (open: boolean) => void
  onSubmit: (draft: ModelProviderDraft) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="form">
        <ModelProviderForm provider={provider} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  )
}

function ModelProviderForm({
  provider: opened,
  onSubmit,
  onCancel,
}: {
  provider?: ModelProvider
  onSubmit: (draft: ModelProviderDraft) => Promise<void>
  onCancel: () => void
}) {
  // The page clears its target the moment the dialog starts to close, so the
  // form keeps the subject it opened on and its title does not flip on the way out.
  const [provider] = useState(opened)
  const [draft, setDraft] = useState<ModelProviderDraft>(() => (provider ? { ...emptyModelProviderDraft(), name: provider.name } : emptyModelProviderDraft()))
  const change = (field: 'name' | 'baseUrl' | 'apiKey') => (event: { target: { value: string } }) => setDraft({ ...draft, [field]: event.target.value })

  return (
    <DialogForm
      title={provider ? 'Edit model provider' : 'New model provider'}
      submitLabel={provider ? 'Save' : 'Create model provider'}
      problem={modelProviderProblem(draft, provider ? 'edit' : 'create')}
      onSubmit={() => onSubmit(draft)}
      onCancel={onCancel}
    >
      <FieldShell label="Name" htmlFor={NAME_ID} required hint="Unique in this organisation">
        <Input id={NAME_ID} placeholder="openrouter" value={draft.name} onChange={change('name')} />
      </FieldShell>
      {provider ? (
        <DetailList>
          <DetailRow label="API format">{API_FORMAT_LABEL[provider.apiFormat]}</DetailRow>
          <DetailRow label="Base URL">
            <span className="truncate font-mono text-fg-2">{provider.baseUrl}</span>
          </DetailRow>
        </DetailList>
      ) : (
        <>
          <FieldShell label="API format" htmlFor={FORMAT_ID} required>
            <Select value={draft.apiFormat} onValueChange={(apiFormat) => setDraft({ ...draft, apiFormat: apiFormat as ModelAPIFormat })}>
              <SelectTrigger id={FORMAT_ID}>
                <SelectValue placeholder="Choose one" />
              </SelectTrigger>
              <SelectContent>
                {Object.values(ModelAPIFormat).map((format) => (
                  <SelectItem key={format} value={format}>
                    {API_FORMAT_LABEL[format]}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </FieldShell>
          <FieldShell label="Base URL" htmlFor={BASE_URL_ID} required hint="Fixed once created">
            <Input id={BASE_URL_ID} className="font-mono" placeholder="https://openrouter.ai/api/v1" value={draft.baseUrl} onChange={change('baseUrl')} />
          </FieldShell>
        </>
      )}
      <FieldShell
        label="API key"
        htmlFor={API_KEY_ID}
        required={!provider}
        hint={provider ? 'Leave blank to keep the current key. A new key replaces it.' : 'Stored by the platform and never shown again'}
      >
        <PasswordInput id={API_KEY_ID} autoComplete="off" value={draft.apiKey} onChange={change('apiKey')} />
      </FieldShell>
    </DialogForm>
  )
}
