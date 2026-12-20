import type { RunQuestion } from '@/api/runs'

/** The agent's questions, where its output would be, once they can no longer
 *  be answered here. */
export function NeedsInputCard({ questions }: { questions: RunQuestion[] }) {
  return (
    <div className="w-fit max-w-full rounded-lg border border-warn-border bg-warn-bg px-4 py-3">
      <p className="text-body font-medium text-foreground">The agent needs input</p>
      <ol className="mt-2 list-decimal space-y-1 pl-5 text-body text-foreground">
        {questions.map((question) => (
          <li key={question.id} className="whitespace-pre-wrap [overflow-wrap:anywhere]">{question.prompt}</li>
        ))}
      </ol>
    </div>
  )
}
