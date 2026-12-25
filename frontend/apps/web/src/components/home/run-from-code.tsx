import { useState } from 'react'
import type { Agent } from '@/api/agents'
import { CALL_LANGUAGES, callCode, SDK_DOCS, type CallLanguage } from '@/calc/agent-code'
import { CodeBlock } from '@/components/shared/code-block'
import { SegmentedControl } from '@/components/ui/segmented-control'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useAgentCall } from '@/hooks/use-agent-call'

/** Where to get the SDK the code uses. HTTP has nothing to install. */
export function InstallLink({ language }: { language: CallLanguage }) {
  if (language === 'http') return null
  const { name, url } = SDK_DOCS[language]
  return (
    <p className="mt-2.5 text-meta text-fg-muted">
      <a href={url} target="_blank" rel="noreferrer" className="underline underline-offset-3 hover:text-foreground">
        Install the {name}
      </a>
    </p>
  )
}

export function RunFromCode({ agents }: { agents: Agent[] }) {
  const [agentId, setAgentId] = useState(agents[0].id)
  const [language, setLanguage] = useState<CallLanguage>('python')
  const agent = agents.find(({ id }) => id === agentId)!
  const call = useAgentCall(agent)
  return (
    <section aria-labelledby="run-from-code" className="min-w-0">
      <h2 id="run-from-code" className="mb-3 text-title font-semibold">
        Run an agent from code
      </h2>
      <div className="mb-2.5 flex items-center gap-2.5">
        <Select value={agentId} onValueChange={setAgentId}>
          <SelectTrigger aria-label="Choose an agent" className="min-w-0 flex-1">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {agents.map(({ id, name }) => (
              <SelectItem key={id} value={id}>
                {name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <SegmentedControl options={CALL_LANGUAGES} value={language} onValueChange={setLanguage} aria-label="Language" />
      </div>
      <CodeBlock key={language} code={callCode(call, language)} label={`Code that runs ${agent.name}`} />
      <InstallLink language={language} />
    </section>
  )
}
