import { useRef, useState, type Dispatch, type SetStateAction } from 'react'
import type { PlatformFile } from '@/api/files'
import type { AttachmentInput } from '@/api/runs'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

// The API's maxItems on every attachments list.
const MAX_ATTACHMENTS = 20

/**
 * Project files handed to the agent. A file is picked from the project's own
 * list or uploaded to it from here, and carries one line telling the agent
 * what it is for. A file already attached leaves the list, so none is
 * attached twice. An upload joins the project's files whether or not the
 * session or run is ever sent.
 */
export function AttachmentsPicker({
  label,
  hint,
  files,
  value,
  onChange,
  onUpload,
  onUploadingChange,
  disabled,
}: {
  label: string
  hint?: string
  files: PlatformFile[]
  value: AttachmentInput[]
  onChange: Dispatch<SetStateAction<AttachmentInput[]>>
  /** Adds a file to the project. Its refusal is said under the picker. */
  onUpload: (file: File) => Promise<PlatformFile>
  /** Told when an upload starts and ends, so the form holds its submit until the file is attached. */
  onUploadingChange: (uploading: boolean) => void
  disabled?: boolean
}) {
  const input = useRef<HTMLInputElement>(null)
  const [uploaded, setUploaded] = useState<PlatformFile[]>([])
  const [uploading, setUploading] = useState(false)
  const [refusal, setRefusal] = useState<string | null>(null)

  const known = [...uploaded, ...files.filter((file) => !uploaded.some(({ id }) => id === file.id))]
  const attached = new Set(value.map((attachment) => attachment.fileId))
  const remaining = known.filter((file) => !attached.has(file.id))
  const full = value.length >= MAX_ATTACHMENTS
  const nameOf = (fileId: string) => known.find((file) => file.id === fileId)?.name ?? fileId

  async function upload(file: File) {
    setRefusal(null)
    setUploading(true)
    onUploadingChange(true)
    try {
      const added = await onUpload(file)
      setUploaded((before) => [added, ...before])
      onChange((current) => [...current, { fileId: added.id, description: '' }])
    } catch (error) {
      setRefusal((error as Error).message)
    } finally {
      setUploading(false)
      onUploadingChange(false)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <span className="text-body font-medium text-foreground">{label}</span>
      {hint && <p className="-mt-1 text-meta text-fg-muted">{hint}</p>}
      {value.map((attachment, index) => (
        <div key={attachment.fileId} className="flex items-center gap-2">
          <span className="w-[200px] flex-none truncate font-mono text-meta text-foreground" title={nameOf(attachment.fileId)}>
            {nameOf(attachment.fileId)}
          </span>
          <Input
            aria-label={`What ${nameOf(attachment.fileId)} is for`}
            placeholder="Use this for the figures in the summary"
            value={attachment.description ?? ''}
            onChange={(event) => onChange(value.map((item, at) => (at === index ? { ...item, description: event.target.value } : item)))}
            disabled={disabled}
          />
          <Button type="button" variant="ghost" size="sm" onClick={() => onChange(value.filter((_, at) => at !== index))} disabled={disabled}>
            Remove
          </Button>
        </div>
      ))}
      {full ? (
        <p className="text-meta text-fg-muted">{MAX_ATTACHMENTS} files is the most one session or run can take.</p>
      ) : (
        <div className="flex flex-wrap items-center gap-2">
          {remaining.length > 0 && (
          // Keyed on what is left so the trigger returns to its placeholder after each pick.
            <Select key={remaining.length} onValueChange={(fileId) => onChange([...value, { fileId, description: '' }])} disabled={disabled}>
              <SelectTrigger aria-label="Attach a project file" className="w-[280px]">
                <SelectValue placeholder="Attach a project file" />
              </SelectTrigger>
              <SelectContent>
                {remaining.map((file) => (
                  <SelectItem key={file.id} value={file.id}>
                    {file.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
          <Button type="button" variant="outline" loading={uploading} onClick={() => input.current!.click()} disabled={disabled}>
          Upload a file
          </Button>
          <input
            ref={input}
            type="file"
            hidden
            onChange={(event) => {
              const [file] = event.target.files!
              // Cleared so choosing the same file again after a refusal fires a change.
              event.target.value = ''
              if (file) void upload(file)
            }}
          />
        </div>
      )}
      {refusal && (
        <p role="alert" className="text-meta text-danger">
          {refusal}
        </p>
      )}
    </div>
  )
}
