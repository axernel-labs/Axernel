import { useMemo, useState } from 'react'
import { prefillText } from '@/calc/contract-schema'
import { formData, formDraft, formFields, initialValues, type FormValues } from '@/calc/schema-form'
import { parseJsonText } from '@/calc/json-tokens'
import { useRunInputJson } from './use-run-input-json'

export type InputMode = 'fields' | 'json'

export type InputAttempt = { ok: true; value: unknown } | { ok: false }

/**
 * A run's input, written against the agent's input schema: as a form when the
 * schema is one a form can say, or as JSON, which is always one switch away.
 * Switching carries what was typed across. `attempt` is a Send: it shows every
 * problem from then on and answers with the data, or not.
 */
export function useRunInput(schema: unknown, carried?: unknown) {
  const fields = useMemo(() => formFields(schema), [schema])
  const [mode, setMode] = useState<InputMode>(fields ? 'fields' : 'json')
  const [values, setValues] = useState<FormValues>(() => (fields ? initialValues(fields, carried) : {}))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [checked, setChecked] = useState(false)
  const json = useRunInputJson(schema, prefillText(schema, carried))

  function change(next: FormValues) {
    setValues(next)
    if (checked && fields) {
      const check = formData(schema, fields, next)
      setErrors(check.ok ? {} : check.errors)
    }
  }

  function switchTo(next: InputMode) {
    if (next === mode || !fields) return
    if (next === 'json') {
      json.reset(JSON.stringify(formDraft(fields, values), null, 2))
    } else {
      try {
        setValues(initialValues(fields, JSON.parse(json.editor.value)))
      } catch {
        // Text that does not parse keeps the form as it was.
      }
    }
    setErrors({})
    setMode(next)
  }

  function attempt(): InputAttempt {
    if (mode === 'json' || !fields) {
      const check = json.attempt()
      return check.ok ? { ok: true, value: check.value } : { ok: false }
    }
    setChecked(true)
    const check = formData(schema, fields, values)
    setErrors(check.ok ? {} : check.errors)
    return check.ok ? { ok: true, value: check.value } : { ok: false }
  }

  /** After a Send: the next input starts from the one just sent. */
  function reset(next: unknown) {
    if (fields) setValues(initialValues(fields, next))
    json.reset(prefillText(schema, next))
    setErrors({})
    setChecked(false)
  }

  /** The input as it stands, checked by nobody: for showing, never sending. */
  function current(): unknown {
    if (mode === 'fields' && fields) return formDraft(fields, values)
    const parsed = parseJsonText(json.editor.value)
    return parsed.ok ? parsed.value : {}
  }

  return { fields, mode, switchTo, values, errors, change, json: json.editor, attempt, current, reset }
}

export type RunInputState = ReturnType<typeof useRunInput>
