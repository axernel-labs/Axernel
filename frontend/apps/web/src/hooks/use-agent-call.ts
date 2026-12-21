import { useEffect, useState } from 'react'
import type { Agent } from '@/api/agents'
import { MCPAuthenticationType } from '@/api/contract'
import { listAllMCPConnections, type MCPConnection } from '@/api/mcp-connections'
import { blankCall, type AgentCall } from '@/calc/agent-code'
import { useCurrentProject } from '@/contexts/current-project-context'

/** The connections a session must be given an authorization for. */
export function needsAuthorization(connection: MCPConnection): boolean {
  return connection.authentication.type !== MCPAuthenticationType.none
}

/** How code in the current project calls this agent. Without the connections
 *  the code still shows, missing only its authorization placeholders. */
export function useAgentCall(agent: Agent): AgentCall {
  const project = useCurrentProject().project!
  const [connections, setConnections] = useState<MCPConnection[]>([])
  const usesConnections = agent.currentVersion.spec.mcpConnections.length > 0
  useEffect(() => {
    if (usesConnections) listAllMCPConnections().then(setConnections, () => {})
  }, [usesConnections])
  return blankCall(project, agent, connections.filter(needsAuthorization).map(({ name }) => name))
}
