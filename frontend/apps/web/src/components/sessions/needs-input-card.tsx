import type { RunQuestion } from '@/api/runs'

/** The agent's questions, where its output would be. They are answered in
 *  the reply at the head of the session. */
export function NeedsInputCard({ questions }: { questions: RunQuestion[] }) {
  return (
    <div className="w-fit max-w-full rounded-lg border border-warn-border bg-warn-bg px-4 py-3">
      <p className="text-body font-medium text-foreground">The agent needs input</p>
      <ol className="mt-2 list-decimal space-y-1 pl-5 text-body text-foreground">
        {questions.map((question) => (
          <li key={question.id}>{question.prompt}</li>
        ))}
      </ol>
    </div>
  )
}
