import { useState } from 'react'
import type { ComputeProvider } from '@/api/compute-providers'
import { FieldShell } from '@/components/branded'
import { DialogForm } from '@/components/shared/dialog-form'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'

const NAME_ID = 'compute-provider-name'

/** Renames a compute provider. Only the name can change. */
export function RenameComputeProviderDialog({
  provider,
  onOpenChange,
  onSubmit,
}: {
  provider: ComputeProvider | null
  onOpenChange: (open: boolean) => void
  onSubmit: (provider: ComputeProvider, name: string) => Promise<void>
}) {
  return (
    <Dialog open={provider !== null} onOpenChange={onOpenChange}>
      <DialogContent size="ask">
        {provider && <RenameForm provider={provider} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />}
      </DialogContent>
    </Dialog>
  )
}

function RenameForm({
  provider: opened,
  onSubmit,
  onCancel,
}: {
  provider: ComputeProvider
  onSubmit: (provider: ComputeProvider, name: string) => Promise<void>
  onCancel: () => void
}) {
  // The page clears its target the moment the dialog starts to close, so the
  // form keeps the provider it opened on.
  const [provider] = useState(opened)
  const [name, setName] = useState(provider.name)

  return (
    <DialogForm
      title="Rename compute provider"
      submitLabel="Save"
      problem={name.trim() ? null : 'Enter a name'}
      onSubmit={() => onSubmit(provider, name.trim())}
      onCancel={onCancel}
    >
      <FieldShell label="Name" htmlFor={NAME_ID} required>
        <Input id={NAME_ID} value={name} autoFocus onChange={(event) => setName(event.target.value)} />
      </FieldShell>
    </DialogForm>
  )
}
