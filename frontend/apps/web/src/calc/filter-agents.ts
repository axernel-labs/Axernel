import type { Agent } from '@/api/agents'

/** The list's search box, applied in the browser: the endpoint only pages.
 *  Matches the agent's name or description. */
export function filterAgents(agents: Agent[], query: string): Agent[] {
  const q = query.trim().toLowerCase()
  if (!q) return agents
  return agents.filter((agent) => agent.name.toLowerCase().includes(q) || agent.description.toLowerCase().includes(q))
}
