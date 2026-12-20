import type { ComputeProvider } from '@/api/compute-providers'
import type { PlatformFile } from '@/api/files'
import { DEFAULT_PROVIDER, type SessionDraft, type SessionDraftErrors } from '@/calc/session-draft'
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
  const patch = (change: Partial<SessionSettings>) => onChange((before) => ({ ...before, ...change }))
  return (
    <div className="flex flex-col gap-5">
      <FieldGrid>
        <FieldShell label="Session name" htmlFor="session-name">
          <Input id="session-name" placeholder="Made up if blank" value={settings.name} onChange={(event) => patch({ name: event.target.value })} disabled={disabled} />
        </FieldShell>
        <FieldShell span={1} label="Compute" htmlFor="session-compute">
          <Select value={settings.computeProviderId} onValueChange={(computeProviderId) => patch({ computeProviderId })} disabled={disabled}>
            <SelectTrigger id="session-compute">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={DEFAULT_PROVIDER}>Organisation default</SelectItem>
              {providers.map(({ id, name, type }) => (
                <SelectItem key={id} value={id}>
                  {`${name} (${type})`}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </FieldShell>
        <FieldShell span={1} label="Idle timeout, minutes" htmlFor="session-idle" hint="0 keeps the sandbox running." error={errors.idleTimeout}>
          <Input
            id="session-idle"
            inputMode="numeric"
            placeholder="Provider default"
            value={settings.idleTimeout}
            onChange={(event) => patch({ idleTimeout: event.target.value })}
            disabled={disabled}
            aria-invalid={Boolean(errors.idleTimeout)}
          />
        </FieldShell>
        <FieldShell inline label="Checkpoints" htmlFor="session-checkpoints" hint="Saved after each run, so the next one picks up where it stopped.">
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
      <FieldShell label="Session secrets" hint="For example one customer's token. Replaces the agent's secret of the same name, and is deleted when the session closes.">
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
