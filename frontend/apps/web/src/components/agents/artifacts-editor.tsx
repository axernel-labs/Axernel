import { Plus } from 'lucide-react'
import { NEW_ARTIFACT, type ArtifactRow } from '@/calc/agent-draft'
import { FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { useRowKeys } from '@/lib/use-row-keys'
import { ListEditorRow } from './list-editor'

/** The files an agent is asked to publish, as rows. A required one that is
 *  missing fails the run; an optional one may be left out. */
export function ArtifactsEditor({ rows, onChange, disabled }: { rows: ArtifactRow[]; onChange: (rows: ArtifactRow[]) => void; disabled?: boolean }) {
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
