import { useEffect, useState } from 'react'
import { listAllAgents, type Agent } from '@/api/agents'
import { useCurrentProject } from '@/contexts/current-project-context'

/** The current project's agents, for saying what uses a shared thing. `null`
 *  until they are read, and for as long as there is no project or they cannot be. */
export function useProjectAgents(): Agent[] | null {
  const projectId = useCurrentProject().project?.id
  const [read, setRead] = useState<{ projectId: string; agents: Agent[] } | null>(null)
  useEffect(() => {
    if (!projectId) return
    let stale = false
    listAllAgents().then(
      (agents) => !stale && setRead({ projectId, agents }),
      // What uses it is a side note: the list itself still shows.
      () => {},
    )
    return () => {
      stale = true
    }
  }, [projectId])
  return read && read.projectId === projectId ? read.agents : null
}
