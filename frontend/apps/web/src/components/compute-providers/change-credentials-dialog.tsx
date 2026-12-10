import { useState } from 'react'
import { ComputeProviderType } from '@/api/contract'
import type { ComputeProvider } from '@/api/compute-providers'
import { missingSentence } from '@/calc/list-in-words'
import { FieldShell } from '@/components/branded'
import { DialogForm } from '@/components/shared/dialog-form'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { PasswordInput } from '@/components/ui/password-input'
import { CREDENTIAL_FIELDS } from './labels'

/** Replaces a compute provider's credentials. The stored ones are never shown. */
export function ChangeCredentialsDialog({
  provider,
  onOpenChange,
  onSubmit,
}: {
  provider: ComputeProvider | null
  onOpenChange: (open: boolean) => void
  onSubmit: (provider: ComputeProvider, credentials: Record<string, string>) => Promise<void>
}) {
  return (
    <Dialog open={provider !== null} onOpenChange={onOpenChange}>
      <DialogContent size="ask">
        {provider && <CredentialsForm provider={provider} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />}
      </DialogContent>
    </Dialog>
  )
}

function CredentialsForm({
  provider: opened,
  onSubmit,
  onCancel,
}: {
  provider: ComputeProvider
  onSubmit: (provider: ComputeProvider, credentials: Record<string, string>) => Promise<void>
  onCancel: () => void
}) {
  // The page clears its target the moment the dialog starts to close, so the
  // form keeps the provider it opened on.
  const [provider] = useState(opened)
  const [values, setValues] = useState<Record<string, string>>({})
  const fields = CREDENTIAL_FIELDS[provider.type]
  const entered = (key: string) => (values[key] ?? '').trim()
  const missing = fields.filter(({ key }) => !entered(key)).map((field) => field.missing)

  return (
    <DialogForm
      title="Change credentials"
      description={
        provider.type === ComputeProviderType.modal
          ? `Replaces the credentials ${provider.name} uses. Modal checks them before they are saved.`
          : `Replaces the credentials ${provider.name} uses.`
      }
      submitLabel="Save"
      problem={missingSentence('Enter', missing)}
      onSubmit={() => onSubmit(provider, Object.fromEntries(fields.map(({ key }) => [key, entered(key)])))}
      onCancel={onCancel}
    >
      {fields.map(({ key, label, hint }) => (
        <FieldShell key={key} label={label} htmlFor={`credential-${key}`} hint={hint} required>
          <PasswordInput
            id={`credential-${key}`}
            autoComplete="off"
            value={values[key] ?? ''}
            onChange={(event) => setValues({ ...values, [key]: event.target.value })}
          />
        </FieldShell>
      ))}
    </DialogForm>
  )
}
