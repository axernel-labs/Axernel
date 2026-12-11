import { Paperclip } from 'lucide-react'
import type { Run, RunQuestion } from '@/api/runs'
import { deriveAnswerPlan } from '@/calc/answer-shape'
import { EyebrowLabel } from '@/components/branded'
import { humanise } from '@/components/branded/status-variant'
import { TextWell } from '@/components/shared/text-well'

function DataInput({ data }: { data: unknown }) {
  const plan = deriveAnswerPlan(data)
  if (plan.kind === 'json') return <TextWell label="Input" text={plan.text} json />
  return (
    <section aria-label="Input" className="flex flex-col gap-2">
      <EyebrowLabel tone="muted">Input</EyebrowLabel>
      <div className="w-fit max-w-full rounded-lg bg-[var(--well)] px-3.5 py-2.5">
        {plan.kind === 'prose' ? (
          <p className="whitespace-pre-wrap text-body text-foreground">{plan.text}</p>
        ) : (
          <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1">
            {plan.rows.map((row) => (
              <div key={row.key} className="contents">
                <dt className="text-body text-fg-muted">{humanise(row.key)}</dt>
                <dd className="whitespace-pre-wrap text-body text-foreground">{row.value}</dd>
              </div>
            ))}
          </dl>
        )}
      </div>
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
        <section aria-label="Input" className="flex flex-col gap-2">
          <EyebrowLabel tone="muted">Reply</EyebrowLabel>
          <dl className="w-fit max-w-full space-y-3 rounded-lg bg-[var(--well)] px-3.5 py-2.5">
            {input.reply.answers.map((answer) => (
              <div key={answer.questionId}>
                <dt className="text-meta text-fg-muted">{questions.find((question) => question.id === answer.questionId)?.prompt ?? answer.questionId}</dt>
                <dd className="mt-1 whitespace-pre-wrap text-body text-foreground">{answer.value}</dd>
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
