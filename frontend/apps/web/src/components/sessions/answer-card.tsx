import { useState } from 'react'
import { answerSections, deriveAnswerPlan, inSchemaOrder } from '@/calc/answer-shape'
import { humanise } from '@/calc/status-variant'
import { Button } from '@/components/ui/button'
import { JsonHighlight } from '@/components/ui/json-highlight'
import { cn } from '@/lib/utils'
import { AnswerFields, AnswerValue } from './answer-value'
import { CodeText } from './code-text'

/** A lead longer than this is a paragraph, and is set as one. */
const HEADLINE_LENGTH = 400

function AnswerText({ value }: { value: unknown }) {
  const plan = deriveAnswerPlan(value)
  if (plan.kind === 'prose') return <p className="whitespace-pre-wrap text-body leading-relaxed"><CodeText text={plan.text} /></p>
  const answer = answerSections(value)
  if (!answer) return <AnswerValue value={value} />
  return (
    <div className="flex flex-col gap-6 text-body">
      {answer.lead && <p className={cn('whitespace-pre-wrap', answer.lead.length <= HEADLINE_LENGTH ? 'text-[18px] font-medium leading-7' : 'leading-relaxed')}><CodeText text={answer.lead} /></p>}
      {answer.facts.length > 0 && <AnswerFields fields={answer.facts} />}
      {answer.sections.map(([key, section]) => (
        <div key={key}>
          <h4 className="mb-1 font-semibold">{humanise(key)}</h4>
          <AnswerValue value={section} />
        </div>
      ))}
    </div>
  )
}

/**
 * The run's answer, read as text in the output schema's order: its headline,
 * its facts, then each list. The JSON it came as is one press away.
 */
export function AnswerCard({ value, outputSchema }: { value: unknown; outputSchema: unknown }) {
  const ordered = inSchemaOrder(value, outputSchema)
  const [asJson, setAsJson] = useState(false)

  return (
    <section aria-label="Answer">
      {asJson ? (
        <pre className="max-h-[480px] overflow-auto whitespace-pre-wrap rounded-md bg-[var(--well)] p-3.5 font-mono text-meta [overflow-wrap:anywhere]">
          <JsonHighlight value={JSON.stringify(ordered, null, 2)} />
        </pre>
      ) : (
        <AnswerText value={ordered} />
      )}
      <Button type="button" variant="ghost" size="sm" className="-mx-2 mt-2 px-2 text-fg-muted" onClick={() => setAsJson(!asJson)}>
        {asJson ? 'Show text' : 'Show JSON'}
      </Button>
    </section>
  )
}
