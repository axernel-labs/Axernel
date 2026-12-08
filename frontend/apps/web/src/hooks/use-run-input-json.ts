import { useState } from 'react'
import { checkRunInput, type RunInputCheck } from '@/calc/contract-schema'

/**
 * A run's input as JSON text and what to say about it, for the new-session
 * form and the follow-up composer alike.
 *
 * A body that opens prefilled is full of blanks nobody has had a chance to
 * fill, so its problems stay quiet until the person types or tries to send.
 */
export function useRunInputJson(schema: unknown, initialText: string) {
  const [text, setText] = useState(initialText)
  const [shown, setShown] = useState(false)

  const check = checkRunInput(text, schema)
  const problems = shown && !check.ok ? check : undefined

  return {
    editor: {
      value: text,
      onChange: (next: string) => {
        setText(next)
        setShown(true)
      },
      error: problems?.error,
      errorLines: problems?.lines,
    },
    /** A send was asked for: problems show from here on, and this is the answer. */
    attempt(): RunInputCheck {
      setShown(true)
      return check
    },
    reset(next: string) {
      setText(next)
      setShown(false)
    },
  }
}
