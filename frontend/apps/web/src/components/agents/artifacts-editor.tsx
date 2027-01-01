import { Plus } from 'lucide-react'
import { NEW_ARTIFACT, type ArtifactMode, type ArtifactRow } from '@/calc/agent-draft'
import { FieldError, FieldGrid, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import { Switch } from '@/components/ui/switch'
import { useRowKeys } from '@/lib/use-row-keys'
import type { AgentFields } from './agent-form-fields'
import { ListEditorRow } from './list-editor'

const MODES: SegmentedControlOption<ArtifactMode>[] = [
  { value: 'none', label: 'None' },
  { value: 'declared', label: 'Declared' },
  { value: 'dynamic', label: 'Dynamic' },
]

const MODE_HINT: Record<ArtifactMode, string> = {
  none: 'The agent returns its answer without publishing files.',
  declared: 'Specify which files the agent should publish.',
  dynamic: 'The agent chooses the file names. All files in the artifact directory count, including files in subfolders.',
}

export function ArtifactsEditor(fields: AgentFields) {
  const { draft, patch, problems, disabled } = fields
  return (
    <div className="flex flex-col gap-4">
      <div>
        <SegmentedControl
          aria-label="Artifact collection"
          options={MODES}
          value={draft.artifactMode}
          onValueChange={(artifactMode) => patch({ artifactMode })}
          disabled={disabled}
        />
        <p className="mt-2 text-body text-fg-muted">{MODE_HINT[draft.artifactMode]}</p>
      </div>
      {draft.artifactMode === 'declared' && (
        <div>
          <DeclaredArtifacts rows={draft.artifacts} onChange={(artifacts) => patch({ artifacts })} disabled={disabled} />
          <FieldError>{problems.artifacts}</FieldError>
        </div>
      )}
      {draft.artifactMode === 'dynamic' && <DynamicArtifactLimits {...fields} />}
    </div>
  )
}

function DynamicArtifactLimits({ draft, patch, problems, disabled }: AgentFields) {
  return (
    <FieldGrid className="grid-cols-1 sm:grid-cols-2">
      <FieldShell span={1} label="Minimum files" htmlFor="agent-min-files" hint="Leave blank to allow zero files." error={problems.minFiles}>
        <Input
          id="agent-min-files"
          inputMode="numeric"
          placeholder="0"
          aria-invalid={Boolean(problems.minFiles)}
          value={draft.minFilesText}
          onChange={(event) => patch({ minFilesText: event.target.value })}
          disabled={disabled}
        />
      </FieldShell>
      <FieldShell
        span={1}
        label="Maximum files"
        htmlFor="agent-max-files"
        hint="Leave blank to let the agent decide how many files to create."
        error={problems.maxFiles}
      >
        <Input
          id="agent-max-files"
          inputMode="numeric"
          placeholder="Agent decides"
          aria-invalid={Boolean(problems.maxFiles)}
          value={draft.maxFilesText}
          onChange={(event) => patch({ maxFilesText: event.target.value })}
          disabled={disabled}
        />
      </FieldShell>
    </FieldGrid>
  )
}

/** The files an agent is asked to publish, as rows. A required one that is
 *  missing fails the run; an optional one may be left out. */
function DeclaredArtifacts({ rows, onChange, disabled }: { rows: ArtifactRow[]; onChange: (rows: ArtifactRow[]) => void; disabled?: boolean }) {
  const patch = (index: number, change: Partial<ArtifactRow>) => onChange(rows.map((row, at) => (at === index ? { ...row, ...change } : row)))
  const rowKeys = useRowKeys(rows.length)

  return (
    <div className="flex flex-col items-start gap-3">
      {rows.map((row, index) => {
        const id = (field: string) => `agent-artifact-${index}-${field}`
        return (
          <ListEditorRow
            key={rowKeys.keys[index]}
            onRemove={() => {
              rowKeys.removed(index)
              onChange(rows.filter((_, at) => at !== index))
            }}
            removeLabel={`Remove artifact ${row.name}`}
            disabled={disabled}
          >
            <FieldShell span={1} label="Name" htmlFor={id('name')} hint="Name shown in the run’s artifact list.">
              <Input id={id('name')} className="font-mono" placeholder="report" value={row.name} onChange={(e) => patch(index, { name: e.target.value })} disabled={disabled} />
            </FieldShell>
            <FieldShell span={1} label="File name" htmlFor={id('file')} hint="Path relative to the artifact directory.">
              <Input id={id('file')} className="font-mono" placeholder="report.pdf" value={row.fileName} onChange={(e) => patch(index, { fileName: e.target.value })} disabled={disabled} />
            </FieldShell>
            <FieldShell span={1} label="Media type" htmlFor={id('media')}>
              <Input id={id('media')} className="font-mono" placeholder="application/pdf" value={row.mediaType} onChange={(e) => patch(index, { mediaType: e.target.value })} disabled={disabled} />
            </FieldShell>
            <FieldShell span={1} label="Required" htmlFor={id('required')} hint={row.required ? 'The run fails without it.' : 'A run may finish without it.'}>
              <div className="flex h-8 items-center">
                <Switch id={id('required')} checked={row.required} onCheckedChange={(required) => patch(index, { required })} disabled={disabled} />
              </div>
            </FieldShell>
          </ListEditorRow>
        )
      })}
      <Button type="button" variant="outline" size="sm" onClick={() => onChange([...rows, NEW_ARTIFACT])} disabled={disabled}>
        <Plus />
        Add artifact
      </Button>
    </div>
  )
}
