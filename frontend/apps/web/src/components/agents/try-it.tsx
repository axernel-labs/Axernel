import { type ReactNode, useCallback, useEffect, useMemo, useState } from 'react'
import { Play } from 'lucide-react'
import type { Agent } from '@/api/agents'
import { parseJsonText } from '@/calc/json-tokens'
import { BlockedAction, reasonList, SectionHeader } from '@/components/branded'
import { MCPAuthorizationFields } from '@/components/sessions/mcp-authorization-fields'
import { RunInputEditor } from '@/components/sessions/run-input-editor'
import { RunResult } from '@/components/sessions/run-result'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { Button } from '@/components/ui/button'
import { useMCPAuthorizations } from '@/hooks/use-mcp-authorizations'
import { useRunInput } from '@/hooks/use-run-input'
import { useFirstRun } from '@/hooks/use-first-run'

type TryItProps = {
  inputSchemaText: string
  outputSchemaText: string
  /** The names on the draft's connection rows. */
  connectionNames: string[]
  example?: Record<string, unknown>
  /** What stops the draft being saved, and so run. */
  problems: string[]
  saveNote: string
  submitLabel: string
  save: () => Promise<Agent | null>
}

/**
 * The draft, run. A session pins a saved version, so pressing Run saves the
 * draft first; the button says so whenever there is something to save.
 */
export function TryIt({ inputSchemaText, outputSchemaText, connectionNames, example, problems, saveNote, submitLabel, save }: TryItProps) {
  const names = connectionNames.filter(Boolean).join('\n')
  const connections = useMemo(() => (names ? names.split('\n').map((connectionName) => ({ connectionName, allowedTools: [] })) : []), [names])
  const mcp = useMCPAuthorizations('session', connections)
  const { firstRun, start } = useFirstRun()
  const [written, setWritten] = useState<{ example?: Record<string, unknown>; text: string } | null>(null)
  const keepInput = useCallback((text: string) => setWritten({ example, text }), [example])
  const [starting, setStarting] = useState(false)
  const [refusal, setRefusal] = useState<string | null>(null)

  async function run(data: unknown) {
    setStarting(true)
    setRefusal(null)
    try {
      const agent = await save()
      if (agent) await start({ agentVersionId: agent.currentVersion.id, ...mcp.request }, { input: { data } })
    } catch (error) {
      setRefusal(await mcp.refreshAfterRefusal(error))
    } finally {
      setStarting(false)
    }
  }

  const output = parseJsonText(outputSchemaText)
  return (
    <div className="flex flex-col gap-4">
      <SectionHeader title="Try it" />
      {/* The input is written against the schema, so a new schema is a new form.
          It takes over what was written, until another example is picked. */}
      <InputForm
        key={`${inputSchemaText}${JSON.stringify(example)}`}
        schemaText={inputSchemaText}
        initial={written && written.example === example ? (JSON.parse(written.text) as unknown) : example}
        onWrite={keepInput}
        blockers={[...problems, ...mcp.blockers]}
        starting={starting}
        submitLabel={submitLabel}
        onRun={(data) => void run(data)}
      >
        <MCPAuthorizationFields mcp={mcp} disabled={starting} />
        <p className="text-meta text-fg-muted">{saveNote}</p>
      </InputForm>
      {refusal && <RequestErrorCard message={refusal} />}
      {firstRun && <RunResult firstRun={firstRun} outputSchema={output.ok ? output.value : undefined} />}
    </div>
  )
}

function InputForm({
  schemaText,
  initial,
  onWrite,
  blockers,
  starting,
  submitLabel,
  onRun,
  children,
}: {
  schemaText: string
  initial: unknown
  /** The input as JSON, each time it differs from what the form opened with. */
  onWrite: (text: string) => void
  blockers: string[]
  starting: boolean
  submitLabel: string
  onRun: (data: unknown) => void
  children: ReactNode
}) {
  const schema = useMemo(() => {
    const parsed = parseJsonText(schemaText)
    return parsed.ok ? parsed.value : undefined
  }, [schemaText])
  const input = useRunInput(schema, initial)
  const text = JSON.stringify(input.current())
  const [opened] = useState(text)

  useEffect(() => {
    if (text !== opened) onWrite(text)
  }, [text, opened, onWrite])

  function handleRun() {
    const checked = input.attempt()
    if (checked.ok) onRun(checked.value)
  }

  return (
    <>
      <RunInputEditor input={input} disabled={starting} />
      {children}
      <BlockedAction reason={reasonList(blockers)}>
        <Button type="button" className="w-full" onClick={handleRun} loading={starting} loadingText="Starting">
          <Play /> {submitLabel}
        </Button>
      </BlockedAction>
    </>
  )
}
