import { useRef, useState } from 'react'
import type { AgentMCPConnection } from '@/api/agents'
import type { PlatformFile } from '@/api/files'
import type { AttachmentInput, CreateRunRequest } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { runTimeout } from '@/calc/session-draft'
import { BlockedAction, FieldShell, reasonList } from '@/components/branded'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { SettingsDisclosure } from '@/components/shared/settings-disclosure'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useMCPAuthorizations } from '@/hooks/use-mcp-authorizations'
import { useRunInput } from '@/hooks/use-run-input'
import { AttachmentsPicker } from './attachments-picker'
import { MCPAuthorizationFields } from './mcp-authorization-fields'
import { RunInputEditor } from './run-input-editor'

export type RunDraft = Pick<CreateRunRequest, 'mcpCredentials' | 'timeoutMinutes'> & { data: unknown; attachments: AttachmentInput[] }

/**
 * The next run of an open session: the input against the agent's input schema
 * and the files this run alone reads. It starts from the last run's input,
 * since a follow-up usually changes a value or two.
 */
export function RunComposer({
  inputSchema,
  mcpConnections,
  mcpDefaults,
  previousInput,
  timeoutMinutes,
  files,
  onUploadFile,
  footnote,
  blockedReason,
  onCancel,
  submit,
}: {
  inputSchema: unknown
  mcpConnections: AgentMCPConnection[]
  mcpDefaults: Session['mcpDefaults']
  previousInput?: unknown
  /** The agent's own limit, which a blank one inherits. */
  timeoutMinutes: number
  files: PlatformFile[]
  onUploadFile: (file: File) => Promise<PlatformFile>
  footnote: string
  /** Why nothing can be sent yet. The input can still be written. */
  blockedReason?: string
  /** Puts the composer away, where the page can show without it. */
  onCancel?: () => void
  submit: (draft: RunDraft) => Promise<void>
}) {
  const mcp = useMCPAuthorizations('run', mcpConnections, mcpDefaults)
  const input = useRunInput(inputSchema, previousInput)
  const [timeout, setTimeoutText] = useState('')
  const [attachments, setAttachments] = useState<AttachmentInput[]>([])
  const [requestError, setRequestError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [uploading, setUploading] = useState(false)
  // Two clicks of one double click both land before React re-renders the
  // disabled button; only a synchronous check stops the second send.
  const submittingRef = useRef(false)
  const limit = runTimeout(timeout)
  const blockers = [...(blockedReason ? [blockedReason] : []), ...mcp.blockers]
  const wantsAttention = !mcp.loading && (mcp.blockers.length > 0 || mcp.connectionsFailed || mcp.fields.some(({ lookupFailed, warning }) => lookupFailed || warning))
  if (uploading) blockers.push('Wait for the file upload to finish.')

  async function handleSend() {
    if (submittingRef.current || blockers.length) return
    const checked = input.attempt()
    if (!checked.ok || limit.error) return
    submittingRef.current = true
    setSubmitting(true)
    setRequestError(null)
    try {
      await submit({ data: checked.value, attachments, ...(limit.minutes === null ? {} : { timeoutMinutes: limit.minutes }), ...mcp.request })
      mcp.reset()
      setAttachments([])
      setTimeoutText('')
      input.reset(checked.value)
    } catch (error) {
      setRequestError(await mcp.refreshAfterRefusal(error))
    } finally {
      submittingRef.current = false
      setSubmitting(false)
    }
  }

  return (
    <div className="flex flex-col gap-3">
      <RunInputEditor input={input} disabled={submitting} />
      <SettingsDisclosure label="Settings for this run" summary="Settings for this run" needed={wantsAttention}>
        <FieldShell label="Time limit, minutes" htmlFor="next-run-timeout" error={limit.error}>
          <Input id="next-run-timeout" inputMode="numeric" placeholder={String(timeoutMinutes)} value={timeout} onChange={(event) => setTimeoutText(event.target.value)} disabled={submitting} />
        </FieldShell>
        <MCPAuthorizationFields mcp={mcp} disabled={submitting} />
        <AttachmentsPicker
          label="Files for this run"
          files={files}
          value={attachments}
          onChange={setAttachments}
          onUpload={onUploadFile}
          onUploadingChange={setUploading}
          disabled={submitting}
        />
      </SettingsDisclosure>
      {requestError && <RequestErrorCard message={requestError} />}
      <div className="flex items-center gap-2">
        <span className="flex-1 text-meta text-fg-muted">{footnote}</span>
        {onCancel && (
          <Button type="button" variant="outline" onClick={onCancel} disabled={submitting}>
            Cancel
          </Button>
        )}
        <BlockedAction reason={reasonList(blockers)}>
          <Button type="button" onClick={() => void handleSend()} loading={submitting} loadingText="Sending">
            Send
          </Button>
        </BlockedAction>
      </div>
    </div>
  )
}
