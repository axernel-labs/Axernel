import { useState } from 'react'
import { Link } from 'react-router-dom'
import type { Agent } from '@/api/agents'
import { callCode, type CodeLanguage } from '@/calc/agent-code'
import { CodeBlock } from '@/components/shared/code-block'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useAgentCall } from '@/hooks/use-agent-call'
import { ROUTES } from '@/lib/routes'

type CallLanguage = Exclude<CodeLanguage, 'yaml'>
const LANGUAGES: SegmentedControlOption<CallLanguage>[] = [
  { value: 'go', label: 'Go' },
  { value: 'http', label: 'HTTP' },
]

export function CredentialsNote({ needsAuthorization = false }: { needsAuthorization?: boolean }) {
  return (
    <p className="mt-2.5 text-meta text-fg-muted">
      Set <code className="font-mono">AXERNEL_URL</code> and <code className="font-mono">AXERNEL_API_TOKEN</code> before running this example.{' '}
      {needsAuthorization && <>Replace <code className="font-mono">AUTHORIZATION_ID</code> with the authorization ID for each MCP connection.{' '}</>}
      <Link to={ROUTES.apiTokens} className="underline underline-offset-3 hover:text-foreground">
        Create a token
      </Link>
    </p>
  )
}

export function RunFromCode({ agents }: { agents: Agent[] }) {
  const [agentId, setAgentId] = useState(agents[0].id)
  const [language, setLanguage] = useState<CallLanguage>('go')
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
        <SegmentedControl options={LANGUAGES} value={language} onValueChange={setLanguage} aria-label="Language" />
      </div>
      <CodeBlock code={callCode(call, language)} label={`Code that runs ${agent.name}`} />
      <CredentialsNote needsAuthorization={!!call.session.mcpCredentials?.length} />
    </section>
  )
}
