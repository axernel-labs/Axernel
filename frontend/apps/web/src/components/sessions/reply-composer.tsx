import { useRef, useState } from 'react'
import type { RunQuestion } from '@/api/runs'
import { FieldError, FieldShell, FormSection } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'

/**
 * The session is waiting on the agent's questions: every one answered, in a
 * reply run that continues the same conversation. `submit` throws the
 * platform's refusal, shown here with the answers kept.
 */
export function ReplyComposer({ questions, submit }: { questions: RunQuestion[]; submit: (answers: { questionId: string; value: string }[]) => Promise<void> }) {
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [showErrors, setShowErrors] = useState(false)
  const [requestError, setRequestError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const submittingRef = useRef(false)

  async function handleSubmit() {
    if (submittingRef.current) return
    setShowErrors(true)
    if (questions.some((question) => !answers[question.id]?.trim())) return
    submittingRef.current = true
    setSubmitting(true)
    setRequestError(null)
    try {
      await submit(questions.map((question) => ({ questionId: question.id, value: answers[question.id].trim() })))
    } catch (error) {
      setRequestError((error as Error).message)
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
      </FormSection>
      {requestError && <FieldError className="px-5 pb-2">{requestError}</FieldError>}
      <div className="px-5 pb-5 pt-4">
        <Button type="button" onClick={() => void handleSubmit()} loading={submitting} loadingText="Sending answers">
          Send answers
        </Button>
      </div>
    </div>
  )
}
