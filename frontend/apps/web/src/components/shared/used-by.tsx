import { Link } from 'react-router-dom'
import type { Agent } from '@/api/agents'
import { countOf } from '@/calc/count-of'
import { Button } from '@/components/ui/button'
import { agentPath } from '@/lib/routes'

/** `null` is not known yet, which is not the same as unused. */
export const usedByLabel = (agents: Agent[] | null) => (agents === null ? '' : agents.length === 0 ? 'Not used' : countOf(agents.length, 'agent'))

/** A way into each agent that uses this. */
export function UsedByLinks({ agents }: { agents: Agent[] }) {
  return (
    <div className="flex flex-wrap gap-2">
      {agents.map(({ id, name }) => (
        <Button key={id} asChild variant="outline" size="sm">
          <Link to={agentPath(id)}>{name}</Link>
        </Button>
      ))}
    </div>
  )
}
