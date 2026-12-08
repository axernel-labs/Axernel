import type { ComputeProvider } from '@/api/compute-providers'
import { DEFAULT_PROVIDER } from '@/calc/session-draft'
import { FieldShell } from '@/components/branded'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'

export const OTHER_PROVIDER = 'other'

/**
 * Where the session runs: the default compute provider, one this browser
 * knows, or any by id (the API cannot list them yet), with the idle timeout
 * and whether checkpoints are saved.
 */
export function ComputeFields({
  providers,
  choice,
  onChoiceChange,
  otherId,
  onOtherIdChange,
  idleTimeout,
  onIdleTimeoutChange,
  checkpointEnabled,
  onCheckpointChange,
  errors,
  disabled,
}: {
  providers: ComputeProvider[]
  choice: string
  onChoiceChange: (choice: string) => void
  otherId: string
  onOtherIdChange: (id: string) => void
  idleTimeout: string
  onIdleTimeoutChange: (minutes: string) => void
  checkpointEnabled: boolean
  onCheckpointChange: (enabled: boolean) => void
  errors: { computeProviderId?: string; idleTimeout?: string }
  disabled: boolean
}) {
  return (
    <>
      <FieldShell label="Compute provider" htmlFor="new-session-compute" hint="The default is the organisation's, then the platform's.">
        <Select value={choice} onValueChange={onChoiceChange} disabled={disabled}>
          <SelectTrigger id="new-session-compute" className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={DEFAULT_PROVIDER}>Default</SelectItem>
            {providers.map((provider) => (
              <SelectItem key={provider.id} value={provider.id}>
                {`${provider.name} (${provider.type})`}
              </SelectItem>
            ))}
            <SelectItem value={OTHER_PROVIDER}>Another, by id</SelectItem>
          </SelectContent>
        </Select>
      </FieldShell>
      {choice === OTHER_PROVIDER && (
        <FieldShell label="Compute provider id" htmlFor="new-session-compute-id" required error={errors.computeProviderId}>
          <Input
            id="new-session-compute-id"
            className="font-mono"
            placeholder="7bf5e72d-f7aa-4e7e-9abf-743106c11e15"
            value={otherId}
            onChange={(event) => onOtherIdChange(event.target.value)}
            disabled={disabled}
            aria-invalid={Boolean(errors.computeProviderId)}
          />
        </FieldShell>
      )}
      <FieldShell label="Idle timeout, minutes" htmlFor="new-session-idle" hint="Blank inherits the provider's. 0 keeps the sandbox however long it idles." error={errors.idleTimeout}>
        <Input
          id="new-session-idle"
          inputMode="numeric"
          placeholder="30"
          value={idleTimeout}
          onChange={(event) => onIdleTimeoutChange(event.target.value)}
          disabled={disabled}
          aria-invalid={Boolean(errors.idleTimeout)}
        />
      </FieldShell>
      <FieldShell label="Checkpoints" htmlFor="new-session-checkpoints" hint="Saved after each run, so the next run resumes where it stopped.">
        <div className="flex h-8 items-center">
          <Switch id="new-session-checkpoints" checked={checkpointEnabled} onCheckedChange={onCheckpointChange} disabled={disabled} />
        </div>
      </FieldShell>
    </>
  )
}
