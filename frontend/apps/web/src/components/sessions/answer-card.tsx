import { deriveAnswerPlan, inSchemaOrder } from '@/calc/answer-shape'
import { EyebrowLabel } from '@/components/branded'
import { humanise } from '@/components/branded/status-variant'
import { TextWell } from '@/components/shared/text-well'

/**
 * The run's output, the block's foreground content with no card around it.
 * A flat object reads as labelled rows in the output schema's order, each
 * value wrapping in full, a single string as prose, anything else as a JSON
 * well.
 */
export function AnswerCard({ value, outputSchema }: { value: unknown; outputSchema: unknown }) {
  const plan = deriveAnswerPlan(inSchemaOrder(value, outputSchema))

  if (plan.kind === 'json') return <TextWell label="Output" text={plan.text} json />

  return (
    <section aria-label="Output" className="flex flex-col gap-2">
      <EyebrowLabel tone="muted">Output</EyebrowLabel>
      {plan.kind === 'prose' ? (
        <p className="whitespace-pre-wrap text-body text-foreground">{plan.text}</p>
      ) : (
        <dl className="grid grid-cols-[minmax(0,140px)_minmax(0,1fr)] gap-x-4 gap-y-2">
          {plan.rows.map((row) => (
            <div key={row.key} className="contents">
              <dt className="text-body text-fg-muted">{humanise(row.key)}</dt>
              <dd className="whitespace-pre-wrap text-body text-foreground">{row.value}</dd>
            </div>
          ))}
        </dl>
      )}
    </section>
  )
}
