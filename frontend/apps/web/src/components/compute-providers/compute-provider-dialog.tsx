import { useState } from 'react'
import { ComputeProviderType } from '@/api/contract'
import type { CreateComputeProviderRequest } from '@/api/compute-providers'
import { FieldGrid, FieldShell } from '@/components/branded'
import { DialogForm, DialogGroup } from '@/components/shared/dialog-form'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PasswordInput } from '@/components/ui/password-input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import {
  computeProviderProblem, emptyComputeProviderDraft, MODAL_DEFAULT_IDLE_TIMEOUT_MINUTES, MODAL_MAX_LIFETIME_MINUTES, preloadsImages, toCreateComputeProvider,
  type ComputeProviderDraft,
} from '@/calc/compute-provider-draft'
import { TYPE_LABEL } from './labels'

type TextField = Exclude<keyof ComputeProviderDraft, 'type' | 'preloadImages'>

export function ComputeProviderDialog({
  open,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (input: CreateComputeProviderRequest) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="form">
        <ComputeProviderForm onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  )
}

function ComputeProviderForm({ onSubmit, onCancel }: { onSubmit: (input: CreateComputeProviderRequest) => Promise<void>; onCancel: () => void }) {
  const [draft, setDraft] = useState(emptyComputeProviderDraft)
  const text = (field: TextField) => ({
    id: `compute-provider-${field}`,
    value: draft[field],
    onChange: (event: { target: { value: string } }) => setDraft({ ...draft, [field]: event.target.value }),
  })
  const isModal = draft.type === ComputeProviderType.modal

  return (
    <DialogForm
      title="New compute provider"
      submitLabel="Create compute provider"
      problem={computeProviderProblem(draft)}
      onSubmit={() => onSubmit(toCreateComputeProvider(draft))}
      onCancel={onCancel}
    >
      <FieldShell label="Name" htmlFor="compute-provider-name" required>
        <Input placeholder="modal-production" {...text('name')} />
      </FieldShell>
      <FieldShell label="Type" htmlFor="compute-provider-type" required>
        <Select value={draft.type} onValueChange={(type) => setDraft({ ...draft, type: type as ComputeProviderType })}>
          <SelectTrigger id="compute-provider-type">
            <SelectValue placeholder="Choose one" />
          </SelectTrigger>
          <SelectContent>
            {Object.values(ComputeProviderType).map((type) => (
              <SelectItem key={type} value={type}>
                {TYPE_LABEL[type]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </FieldShell>
      {draft.type === ComputeProviderType.docker && (
        <>
          <FieldShell label="Docker host" htmlFor="compute-provider-dockerHost" required hint="A local Unix socket">
            <Input className="font-mono" placeholder="unix:///var/run/docker.sock" {...text('dockerHost')} />
          </FieldShell>
          <FieldShell label="Network" htmlFor="compute-provider-dockerNetwork" hint="Docker network used to reach sandboxes by container name.">
            <Input className="font-mono" placeholder="axernel-sandboxes" {...text('dockerNetwork')} />
          </FieldShell>
        </>
      )}
      {isModal && (
        <>
          <FieldGrid>
            <FieldShell span={1} label="App name" htmlFor="compute-provider-modalAppName" required>
              <Input className="font-mono" placeholder="axernel-sandboxes" {...text('modalAppName')} />
            </FieldShell>
            <FieldShell span={1} label="Environment" htmlFor="compute-provider-modalEnvironment" hint="Modal's default when blank">
              <Input className="font-mono" placeholder="main" {...text('modalEnvironment')} />
            </FieldShell>
          </FieldGrid>
          <FieldGrid>
            <FieldShell span={1} label="Token ID" htmlFor="compute-provider-modalTokenId" required>
              <PasswordInput autoComplete="off" {...text('modalTokenId')} />
            </FieldShell>
            <FieldShell span={1} label="Token secret" htmlFor="compute-provider-modalTokenSecret" required>
              <PasswordInput autoComplete="off" {...text('modalTokenSecret')} />
            </FieldShell>
          </FieldGrid>
        </>
      )}
      {preloadsImages(draft.type) && (
        <Label className="flex items-center gap-2 text-body">
          <Checkbox checked={draft.preloadImages} onCheckedChange={(preloadImages) => setDraft({ ...draft, preloadImages })} />
          Preload environment images
        </Label>
      )}
      {draft.type === ComputeProviderType.opensandbox && (
        <>
          <FieldShell label="Base URL" htmlFor="compute-provider-openSandboxBaseUrl" required>
            <Input className="font-mono" placeholder="https://opensandbox.example.com" {...text('openSandboxBaseUrl')} />
          </FieldShell>
          <FieldShell label="API key" htmlFor="compute-provider-openSandboxApiKey" required hint="Stored by the platform and never shown again">
            <PasswordInput autoComplete="off" {...text('openSandboxApiKey')} />
          </FieldShell>
        </>
      )}
      {draft.type && (
        <DialogGroup label="Limits" description="Leave blank for no lifetime limit and the default idle timeout.">
          <FieldGrid>
            <FieldShell
              span={1}
              label="Max lifetime, minutes"
              htmlFor="compute-provider-maxLifetimeMinutes"
              hint={isModal ? `At most ${MODAL_MAX_LIFETIME_MINUTES} for Modal` : 'At least 1'}
            >
              <Input inputMode="numeric" className="font-mono tabular-nums" placeholder="60" {...text('maxLifetimeMinutes')} />
            </FieldShell>
            <FieldShell
              span={1}
              label="Idle timeout, minutes"
              htmlFor="compute-provider-idleTimeoutMinutes"
              hint={isModal ? `0 disables the idle timeout. Modal defaults to ${MODAL_DEFAULT_IDLE_TIMEOUT_MINUTES} minutes.` : '0 disables the idle timeout.'}
            >
              <Input inputMode="numeric" className="font-mono tabular-nums" placeholder="10" {...text('idleTimeoutMinutes')} />
            </FieldShell>
          </FieldGrid>
        </DialogGroup>
      )}
    </DialogForm>
  )
}
