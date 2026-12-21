import { Paperclip } from 'lucide-react'
import type { Run, RunQuestion } from '@/api/runs'
import { deriveAnswerPlan } from '@/calc/answer-shape'
import { humanise } from '@/calc/status-variant'
import { JsonHighlight } from '@/components/ui/json-highlight'

function DataInput({ data }: { data: unknown }) {
  const plan = deriveAnswerPlan(data)
  return (
    <section aria-label="Input">
      {plan.kind === 'json' ? (
        <pre className="max-h-[240px] overflow-auto whitespace-pre-wrap rounded-md bg-[var(--well)] p-3 font-mono text-meta [overflow-wrap:anywhere]">
          <JsonHighlight value={plan.text} />
        </pre>
      ) : plan.kind === 'prose' ? (
        <p className="max-h-[240px] overflow-auto whitespace-pre-wrap text-body text-fg-2 [overflow-wrap:anywhere]">{plan.text}</p>
      ) : (
        <dl className="flex flex-wrap gap-x-5 gap-y-1">
          {plan.rows.map((row) => (
            <div key={row.key} className="flex min-w-0 gap-2">
              <dt className="flex-none text-body text-fg-muted">{humanise(row.key)}</dt>
              <dd className="min-w-0 whitespace-pre-wrap text-body text-fg-2 [overflow-wrap:anywhere]">{row.value}</dd>
            </div>
          ))}
        </dl>
      )}
    </section>
  )
}

/**
 * What the run was given: its data, or the answers to the questions of the
 * run it replied to, and the files attached to it.
 */
export function RunInputView({ input, questions }: { input: Run['spec']['input']; questions: RunQuestion[] }) {
  const attachments = input.attachments ?? []
  return (
    <div className="flex flex-col gap-2">
      {'data' in input ? (
        <DataInput data={input.data} />
      ) : (
        <section aria-label="Reply">
          <dl className="space-y-3">
            {input.reply.answers.map((answer) => (
              <div key={answer.questionId}>
                <dt className="whitespace-pre-wrap text-meta text-fg-muted [overflow-wrap:anywhere]">{questions.find((question) => question.id === answer.questionId)?.prompt ?? answer.questionId}</dt>
                <dd className="mt-1 max-h-[240px] overflow-auto whitespace-pre-wrap text-body text-foreground [overflow-wrap:anywhere]">{answer.value}</dd>
              </div>
            ))}
          </dl>
        </section>
      )}
      {attachments.length > 0 && (
        <p className="flex items-center gap-1.5 text-meta text-fg-muted">
          <Paperclip aria-hidden="true" className="h-3.5 w-3.5 flex-none" />
          <span className="font-mono text-foreground">{attachments.map((attachment) => attachment.name).join(', ')}</span>
        </p>
      )}
    </div>
  )
}
