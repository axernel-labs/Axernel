import { codeSpans } from '@/calc/answer-shape'

/** An answer's text, with what it put in backticks set as code. */
export function CodeText({ text }: { text: string }) {
  return codeSpans(text).map((span, index) =>
    span.code ? (
      <code key={index} className="rounded bg-[var(--well)] px-1 font-mono text-[0.9em]">
        {span.text}
      </code>
    ) : (
      span.text
    ),
  )
}
