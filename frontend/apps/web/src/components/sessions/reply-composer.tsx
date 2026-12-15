import { useRef, useState } from 'react'
import type { AgentMCPConnection } from '@/api/agents'
import type { CreateRunRequest, RunQuestion, RunReplyAnswer } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { BlockedAction, FieldError, FieldShell, FormSection, reasonList } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { useMCPAuthorizations } from '@/hooks/use-mcp-authorizations'
import { MCPAuthorizationFields } from './mcp-authorization-fields'

export type ReplyDraft = Pick<CreateRunRequest, 'mcpCredentials'> & { answers: RunReplyAnswer[] }

/**
 * The session is waiting on the agent's questions: every one answered, in a
 * reply run that continues the same conversation. `submit` throws the
 * platform's refusal, shown here with the answers kept.
 */
export function ReplyComposer({ questions, mcpConnections, mcpDefaults, submit }: {
  questions: RunQuestion[]
  mcpConnections: AgentMCPConnection[]
  mcpDefaults: Session['mcpDefaults']
  submit: (draft: ReplyDraft) => Promise<void>
}) {
  const mcp = useMCPAuthorizations('run', mcpConnections, mcpDefaults)
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [showErrors, setShowErrors] = useState(false)
  const [requestError, setRequestError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const submittingRef = useRef(false)

  async function handleSubmit() {
    if (submittingRef.current || mcp.blockers.length) return
    setShowErrors(true)
    if (questions.some((question) => !answers[question.id]?.trim())) return
    submittingRef.current = true
    setSubmitting(true)
    setRequestError(null)
    try {
      await submit({
        answers: questions.map((question) => ({ questionId: question.id, value: answers[question.id].trim() })),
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
    <div className="flex flex-col rounded-lg border border-warn-border bg-warn-bg pt-2">
      <FormSection label="The agent needs input">
        <p className="text-body text-fg-muted">Answer every question to continue the same conversation.</p>
        {questions.map((question) => (
          <FieldShell
            key={question.id}
            label={question.prompt}
            htmlFor={`reply-${question.id}`}
            required
            error={showErrors && !answers[question.id]?.trim() ? 'Enter an answer' : undefined}
          >
            <Textarea
              id={`reply-${question.id}`}
              rows={2}
              value={answers[question.id] ?? ''}
              onChange={(event) => setAnswers((current) => ({ ...current, [question.id]: event.target.value }))}
              disabled={submitting}
            />
          </FieldShell>
        ))}
        <MCPAuthorizationFields mcp={mcp} disabled={submitting} />
      </FormSection>
      {requestError && <FieldError className="px-5 pb-2">{requestError}</FieldError>}
      <div className="px-5 pb-5 pt-4">
        <BlockedAction reason={reasonList(mcp.blockers)}>
          <Button type="button" onClick={() => void handleSubmit()} loading={submitting} loadingText="Sending answers">
            Send answers
          </Button>
        </BlockedAction>
      </div>
    </div>
  )
}
