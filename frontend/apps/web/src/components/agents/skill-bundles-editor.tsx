import type { SkillBundle } from '@/api/skill-bundles'
import { NEW_SKILL_BUNDLE, type SkillBundleRow, versionNumbers } from '@/calc/agent-draft'
import { FieldShell } from '@/components/branded'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { ROUTES } from '@/lib/routes'
import { useRowKeys } from '@/lib/use-row-keys'
import { ListEditor, ListEditorRow } from './list-editor'

/** Skill bundles by name, each pinned to a version: a new bundle version
 *  reaches the agent only when it is edited to use it. */
export function SkillBundlesEditor({
  rows,
  onChange,
  bundles,
  disabled,
}: {
  rows: SkillBundleRow[]
  onChange: (rows: SkillBundleRow[]) => void
  bundles: SkillBundle[]
  disabled?: boolean
}) {
  const patch = (index: number, change: Partial<SkillBundleRow>) => onChange(rows.map((row, at) => (at === index ? { ...row, ...change } : row)))
  const rowKeys = useRowKeys(rows.length)

  return (
    <ListEditor
      addLabel="Add skill bundle"
      onAdd={() => onChange([...rows, NEW_SKILL_BUNDLE])}
      available={bundles.length > 0}
      missing={{ text: 'This organisation has no skill bundles yet.', to: ROUTES.skillBundles, linkLabel: 'Add one' }}
      disabled={disabled}
    >
      {rows.map((row, index) => {
        const id = (field: string) => `agent-skill-bundle-${index}-${field}`
        const bundle = bundles.find((candidate) => candidate.name === row.name)
        return (
          <ListEditorRow
            key={rowKeys.keys[index]}
            onRemove={() => {
              rowKeys.removed(index)
              onChange(rows.filter((_, at) => at !== index))
            }}
            removeLabel={`Remove skill bundle ${row.name}`}
            disabled={disabled}
          >
            <FieldShell span={1} label="Skill bundle" htmlFor={id('name')}>
              <Select
                value={row.name}
                onValueChange={(name) => patch(index, { name, version: bundles.find((candidate) => candidate.name === name)!.currentVersion.version })}
                disabled={disabled}
              >
                <SelectTrigger id={id('name')}>
                  <SelectValue placeholder="Choose a skill bundle" />
                </SelectTrigger>
                <SelectContent>
                  {bundles.map((candidate) => (
                    <SelectItem key={candidate.id} value={candidate.name}>
                      {candidate.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FieldShell>
            <FieldShell span={1} label="Version" htmlFor={id('version')}>
              <Select value={row.version ? String(row.version) : ''} onValueChange={(version) => patch(index, { version: Number(version) })} disabled={disabled || !bundle}>
                <SelectTrigger id={id('version')}>
                  <SelectValue placeholder="Choose a skill bundle first" />
                </SelectTrigger>
                <SelectContent>
                  {bundle &&
                    versionNumbers(bundle.currentVersion.version).map((version) => (
                      <SelectItem key={version} value={String(version)}>
                        {version === bundle.currentVersion.version ? `Version ${version}, current` : `Version ${version}`}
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
