import type { Secret } from '@/api/secrets'
import { NEW_SECRET, type SecretRow, versionNumbers } from '@/calc/agent-draft'
import { FieldShell } from '@/components/branded'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { ROUTES } from '@/lib/routes'
import { useRowKeys } from '@/lib/use-row-keys'
import { ListEditor, ListEditorRow } from './list-editor'

/** Project secrets set as environment variables for the agent's tools, each
 *  pinned to a secret version. Values are never typed here. */
export function SecretsEditor({
  rows,
  onChange,
  secrets,
  disabled,
}: {
  rows: SecretRow[]
  onChange: (rows: SecretRow[]) => void
  secrets: Secret[]
  disabled?: boolean
}) {
  const patch = (index: number, change: Partial<SecretRow>) => onChange(rows.map((row, at) => (at === index ? { ...row, ...change } : row)))
  const rowKeys = useRowKeys(rows.length)

  return (
    <ListEditor
      addLabel="Add variable"
      onAdd={() => onChange([...rows, NEW_SECRET])}
      available={secrets.length > 0}
      missing={{ text: 'This project has no secrets yet.', to: ROUTES.secrets, linkLabel: 'Add one' }}
      disabled={disabled}
    >
      {rows.map((row, index) => {
        const id = (field: string) => `agent-secret-${index}-${field}`
        const secret = secrets.find((candidate) => candidate.id === row.secretId)
        // ponytail: keys come from the current version; a row pinned to an
        // older version keeps its own key as an option.
        const keys = secret ? [...new Set([...secret.currentVersion.keys, ...(row.key ? [row.key] : [])])] : []
        return (
          <ListEditorRow
            key={rowKeys.keys[index]}
            onRemove={() => {
              rowKeys.removed(index)
              onChange(rows.filter((_, at) => at !== index))
            }}
            removeLabel={`Remove variable ${row.variable}`}
            disabled={disabled}
          >
            <FieldShell span={1} label="Environment variable" htmlFor={id('variable')}>
              <Input id={id('variable')} className="font-mono" placeholder="GITHUB_TOKEN" value={row.variable} onChange={(event) => patch(index, { variable: event.target.value })} disabled={disabled} />
            </FieldShell>
            <FieldShell span={1} label="Secret" htmlFor={id('secret')}>
              <Select
                value={row.secretId}
                onValueChange={(secretId) => patch(index, { secretId, version: secrets.find((candidate) => candidate.id === secretId)!.currentVersion.version, key: '' })}
                disabled={disabled}
              >
                <SelectTrigger id={id('secret')}>
                  <SelectValue placeholder="Choose a secret" />
                </SelectTrigger>
                <SelectContent>
                  {secrets.map((candidate) => (
                    <SelectItem key={candidate.id} value={candidate.id}>
                      {candidate.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FieldShell>
            <FieldShell span={1} label="Version" htmlFor={id('version')}>
              <Select value={row.version ? String(row.version) : ''} onValueChange={(version) => patch(index, { version: Number(version) })} disabled={disabled || !secret}>
                <SelectTrigger id={id('version')}>
                  <SelectValue placeholder="Choose a secret first" />
                </SelectTrigger>
                <SelectContent>
                  {secret &&
                    versionNumbers(secret.currentVersion.version).map((version) => (
                      <SelectItem key={version} value={String(version)}>
                        {version === secret.currentVersion.version ? `Version ${version}, current` : `Version ${version}`}
                      </SelectItem>
                    ))}
                </SelectContent>
              </Select>
            </FieldShell>
            <FieldShell span={1} label="Key" htmlFor={id('key')}>
              <Select value={row.key} onValueChange={(key) => patch(index, { key })} disabled={disabled || !secret}>
                <SelectTrigger id={id('key')} className="font-mono">
                  <SelectValue placeholder={secret ? 'Choose a key' : 'Choose a secret first'} />
                </SelectTrigger>
                <SelectContent>
                  {keys.map((key) => (
                    <SelectItem key={key} value={key} className="font-mono">
                      {key}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FieldShell>
          </ListEditorRow>
        )
      })}
    </ListEditor>
  )
}
