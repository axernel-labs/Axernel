import type { Agent } from '@/api/agents'
import { FieldShell } from '@/components/branded'
import { OpenInTab } from '@/components/shared/open-in-tab'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { agentPath } from '@/lib/routes'

/** The Select of the project's agents, with the chosen one's own page one
 *  press away. The session pins the agent's current version. */
export function AgentPicker({ agents, value, onChange, disabled }: { agents: Agent[]; value: string; onChange: (agentId: string) => void; disabled?: boolean }) {
  const agent = agents.find((candidate) => candidate.id === value)
  return (
    <FieldShell label="Agent" htmlFor="new-session-agent" required hint={agent && `Pins version ${agent.currentVersion.version}, its current one.`}>
      <div className="flex items-center gap-2">
        <Select value={value} onValueChange={onChange} disabled={disabled}>
          <SelectTrigger id="new-session-agent" className="min-w-0 flex-1">
            <SelectValue placeholder="Pick an agent" />
          </SelectTrigger>
          <SelectContent>
            {agents.map((each) => (
              <SelectItem key={each.id} value={each.id}>
                {each.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {value && <OpenInTab to={agentPath(value)} label="Open agent" />}
      </div>
    </FieldShell>
  )
}
