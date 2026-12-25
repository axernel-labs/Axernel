import type { ComputeProvider } from '@/api/compute-providers'
import type { PlatformFile } from '@/api/files'
import { DEFAULT_PROVIDER, type SessionDraft, type SessionDraftErrors } from '@/calc/session-draft'
import { computeProviderLabel } from '@/components/compute-providers/labels'
import { FieldError, FieldGrid, FieldShell, KeyValueRows } from '@/components/branded'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { AttachmentsPicker } from './attachments-picker'

export type SessionSettings = Omit<SessionDraft, 'agentVersionId'>

const blankRow = () => ({ key: '', value: '' })

/** What a session is created with and keeps: every run in it uses these. */
export function SessionSettingsFields({
  settings,
  onChange,
  errors,
  providers,
  files,
  onUploadFile,
  onUploadingChange,
  disabled,
}: {
  settings: SessionSettings
  onChange: (change: (before: SessionSettings) => SessionSettings) => void
  errors: SessionDraftErrors
  providers: ComputeProvider[]
  files: PlatformFile[]
  onUploadFile: (file: File) => Promise<PlatformFile>
  onUploadingChange: (uploading: boolean) => void
  disabled: boolean
}) {
  const provider = providers.find((item) => item.id === settings.computeProviderId)
  const patch = (change: Partial<SessionSettings>) => onChange((before) => ({ ...before, ...change }))
  return (
    <div className="flex flex-col gap-5">
      <FieldGrid>
        <FieldShell label="Session name" htmlFor="session-name" hint="Leave blank to generate a name.">
          <Input id="session-name" placeholder="Release notes review" value={settings.name} onChange={(event) => patch({ name: event.target.value })} disabled={disabled} />
        </FieldShell>
        <FieldShell span={1} label="Compute provider" htmlFor="session-compute" hint="Uses the organisation default if set, otherwise the platform default.">
          <Select value={settings.computeProviderId} onValueChange={(computeProviderId) => patch({ computeProviderId })} disabled={disabled}>
            <SelectTrigger id="session-compute">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={DEFAULT_PROVIDER}>Default provider</SelectItem>
              {providers.map((provider) => (
                <SelectItem key={provider.id} value={provider.id}>
                  {computeProviderLabel(provider)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </FieldShell>
        <FieldShell
          span={1}
          label="Keep compute alive after a run (minutes)"
          htmlFor="session-idle"
          hint="Leave blank to use the compute provider's default. Enter 0 to disable idle deletion."
          error={errors.idleTimeout}
        >
          <Input
            id="session-idle"
            inputMode="numeric"
            placeholder={provider ? String(provider.idleTimeoutMinutes ?? 0) : 'Provider default'}
            value={settings.idleTimeout}
            onChange={(event) => patch({ idleTimeout: event.target.value })}
            disabled={disabled}
            aria-invalid={Boolean(errors.idleTimeout)}
          />
        </FieldShell>
        <FieldShell inline label="Checkpoints" htmlFor="session-checkpoints" hint="Save the workspace after a run so it can be restored if the sandbox is replaced.">
          <Switch id="session-checkpoints" checked={settings.checkpointEnabled} onCheckedChange={(checkpointEnabled) => patch({ checkpointEnabled })} disabled={disabled} />
        </FieldShell>
      </FieldGrid>
      <AttachmentsPicker
        label="Files for every run"
        files={files}
        value={settings.attachments}
        onChange={(next) => onChange((before) => ({ ...before, attachments: typeof next === 'function' ? next(before.attachments) : next }))}
        onUpload={onUploadFile}
        onUploadingChange={onUploadingChange}
        disabled={disabled}
      />
      <FieldShell label="Metadata" hint="Your own labels, kept on the session." error={errors.metadata}>
        <KeyValueRows rows={settings.metadata} onChange={(metadata) => patch({ metadata })} makeRow={blankRow} addLabel="Add metadata" keyPlaceholder="customer" valuePlaceholder="acme" keyLabel="Label" removeLabel="Remove label" />
      </FieldShell>
      <FieldShell label="Session secrets" hint="A session value overrides the agent’s value for the same environment variable. Closing the session deletes the override.">
        <KeyValueRows
          rows={settings.secrets}
          onChange={(secrets) => patch({ secrets })}
          makeRow={blankRow}
          addLabel="Add secret"
          keyPlaceholder="CUSTOMER_TOKEN"
          keyLabel="Variable"
          removeLabel="Remove secret"
          renderValue={(row, _, update) => (
            <Input type="password" autoComplete="off" aria-label="Secret value" placeholder="Value" value={row.value} onChange={(event) => update({ value: event.target.value })} className="flex-1" />
          )}
        />
        <FieldError>{errors.secrets}</FieldError>
      </FieldShell>
    </div>
  )
}
