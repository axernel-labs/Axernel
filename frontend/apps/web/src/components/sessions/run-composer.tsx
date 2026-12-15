import { useRef, useState, type ReactNode } from 'react'
import type { AgentMCPConnection } from '@/api/agents'
import type { PlatformFile } from '@/api/files'
import type { AttachmentInput, CreateRunRequest } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { BlockedAction, FormSection, reasonList } from '@/components/branded'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { Button } from '@/components/ui/button'
import { useMCPAuthorizations } from '@/hooks/use-mcp-authorizations'
import { useRunInput } from '@/hooks/use-run-input'
import { AttachmentsPicker } from './attachments-picker'
import { MCPAuthorizationFields } from './mcp-authorization-fields'
import { RunInputEditor } from './run-input-editor'

export type RunDraft = Pick<CreateRunRequest, 'mcpCredentials'> & { data: unknown; attachments: AttachmentInput[] }

/**
 * The next run of an open session: the input against the agent's input schema
 * and the files this run alone reads. It starts from the last run's input,
 * since a follow-up usually changes a value or two.
 *
 * `submit` is the one seam to the network; it throws the platform's refusal,
 * which is shown here and keeps the draft. `locked` keeps the box in view
 * while a run works, every control disabled, with the reason above Send.
 */
export function RunComposer({
  inputSchema,
  mcpConnections,
  mcpDefaults,
  previousInput,
  files,
  onUploadFile,
  locked,
  lockedReason,
  footnote,
  submit,
}: {
  inputSchema: unknown
  mcpConnections: AgentMCPConnection[]
  mcpDefaults: Session['mcpDefaults']
  previousInput?: unknown
  files: PlatformFile[]
  onUploadFile: (file: File) => Promise<PlatformFile>
  locked: boolean
  lockedReason?: ReactNode
  footnote: string
  submit: (draft: RunDraft) => Promise<void>
}) {
  const mcp = useMCPAuthorizations(mcpConnections, mcpDefaults)
  const input = useRunInput(inputSchema, previousInput)
  const [attachments, setAttachments] = useState<AttachmentInput[]>([])
  const [requestError, setRequestError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [uploading, setUploading] = useState(false)
  // Two clicks of one double click both land before React re-renders the
  // disabled button; only a synchronous check stops the second send.
  const submittingRef = useRef(false)
  const disabled = locked || submitting
  const blockers = [...mcp.blockers]
  if (uploading) blockers.push('Wait for the file upload to finish.')
  if (locked) blockers.push('Wait for the current run to finish.')

  async function handleSend() {
    if (submittingRef.current || disabled || blockers.length) return
    const checked = input.attempt()
    if (!checked.ok) return
    submittingRef.current = true
    setSubmitting(true)
    setRequestError(null)
    try {
      await submit({ data: checked.value, attachments, ...mcp.request })
      mcp.reset()
      setAttachments([])
      input.reset(checked.value)
    } catch (error) {
      setRequestError((error as Error).message)
    } finally {
      submittingRef.current = false
      setSubmitting(false)
    }
  }

  return (
    <div className="flex flex-col rounded-lg border border-border-subtle pt-2">
      <FormSection label="Next run">
        <RunInputEditor input={input} disabled={disabled} />
        <MCPAuthorizationFields mcp={mcp} disabled={disabled} scope="run" />
        <AttachmentsPicker
          label="Files for this run"
          files={files}
          value={attachments}
          onChange={setAttachments}
          onUpload={onUploadFile}
          onUploadingChange={setUploading}
          disabled={disabled}
        />
        {requestError && <RequestErrorCard message={requestError} />}
      </FormSection>
      <div className="flex flex-col gap-2 px-5 pb-5 pt-4">
        {locked && lockedReason && <div className="text-meta text-fg-muted">{lockedReason}</div>}
        <div className="flex items-center justify-between gap-3">
          <span className="text-meta text-fg-muted">{footnote}</span>
          <BlockedAction reason={reasonList(blockers)}>
            <Button type="button" onClick={() => void handleSend()} loading={submitting} loadingText="Sending">
              Send
            </Button>
          </BlockedAction>
        </div>
      </div>
    </div>
  )
}
