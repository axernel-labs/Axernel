import { useRef, useState } from 'react'
import type { AgentMCPConnection } from '@/api/agents'
import type { PlatformFile } from '@/api/files'
import type { AttachmentInput, CreateRunRequest, RunQuestion, RunReplyAnswer } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { BlockedAction, FieldError, reasonList } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { useMCPAuthorizations } from '@/hooks/use-mcp-authorizations'
import { AttachmentsPicker } from './attachments-picker'
import { MCPAuthorizationFields } from './mcp-authorization-fields'

export type ReplyDraft = Pick<CreateRunRequest, 'mcpCredentials'> & { answers: RunReplyAnswer[]; attachments: AttachmentInput[] }

/**
 * The agent's questions, where its answer would be, each answered under its
 * own text. The answers go in a reply run that continues the same
 * conversation, with any file the agent asked for. `submit` throws the
 * platform's refusal, shown here with the answers kept.
 */
export function ReplyComposer({ questions, mcpConnections, mcpDefaults, files, onUploadFile, submit }: {
  questions: RunQuestion[]
  mcpConnections: AgentMCPConnection[]
  mcpDefaults: Session['mcpDefaults']
  files: PlatformFile[]
  onUploadFile: (file: File) => Promise<PlatformFile>
  submit: (draft: ReplyDraft) => Promise<void>
}) {
  const mcp = useMCPAuthorizations('run', mcpConnections, mcpDefaults)
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [attachments, setAttachments] = useState<AttachmentInput[]>([])
  const [uploading, setUploading] = useState(false)
  const [showErrors, setShowErrors] = useState(false)
  const [requestError, setRequestError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const submittingRef = useRef(false)
  const blockers = uploading ? [...mcp.blockers, 'Wait for the file upload to finish.'] : mcp.blockers

  async function handleSubmit() {
    if (submittingRef.current || blockers.length) return
    setShowErrors(true)
    if (questions.some((question) => !answers[question.id]?.trim())) return
    submittingRef.current = true
    setSubmitting(true)
    setRequestError(null)
    try {
      await submit({
        answers: questions.map((question) => ({ questionId: question.id, value: answers[question.id].trim() })),
        attachments,
        ...mcp.request,
      })
    } catch (error) {
      setRequestError(await mcp.refreshAfterRefusal(error))
    } finally {
      submittingRef.current = false
      setSubmitting(false)
    }
  }

  return (
    <section aria-label="The agent needs input" className="flex flex-col gap-5 rounded-lg border border-warn-border bg-warn-bg p-5">
      <div>
        <h3 className="text-title font-semibold">The agent needs input</h3>
        <p className="text-body text-fg-muted">Answer every question to continue the same conversation.</p>
      </div>
      {questions.map((question) => {
        const missing = showErrors && !answers[question.id]?.trim()
        return (
          <div key={question.id} className="flex flex-col gap-2">
            {/* Not a FieldShell: that keeps a label to one line, and a question can be a paragraph. */}
            <Label htmlFor={`reply-${question.id}`} className="block whitespace-pre-wrap leading-normal select-text [overflow-wrap:anywhere]">
              {question.prompt}
            </Label>
            <Textarea
              id={`reply-${question.id}`}
              rows={2}
              className="max-h-[320px]"
              value={answers[question.id] ?? ''}
              onChange={(event) => setAnswers((current) => ({ ...current, [question.id]: event.target.value }))}
              aria-invalid={missing || undefined}
              aria-describedby={missing ? `reply-${question.id}-error` : undefined}
              disabled={submitting}
            />
            {missing && <div id={`reply-${question.id}-error`}><FieldError className="mt-0">Enter an answer</FieldError></div>}
          </div>
        )
      })}
      <AttachmentsPicker
        label="Files for this reply"
        files={files}
        value={attachments}
        onChange={setAttachments}
        onUpload={onUploadFile}
        onUploadingChange={setUploading}
        disabled={submitting}
      />
      <MCPAuthorizationFields mcp={mcp} disabled={submitting} />
      {requestError && <FieldError>{requestError}</FieldError>}
      <div>
        <BlockedAction reason={reasonList(blockers)}>
          <Button type="button" onClick={() => void handleSubmit()} loading={submitting} loadingText="Sending answers">
            Send answers
          </Button>
        </BlockedAction>
      </div>
    </section>
  )
}
