import { useEffect, useRef, useState } from 'react'
import { useLocation } from 'react-router-dom'
import { listAgents } from '@/api/agents'
import { PLATFORM_WRITTEN } from '@/api/client'
import { listEnvironments } from '@/api/environments'
import { listFiles } from '@/api/files'
import { listMCPConnections } from '@/api/mcp-connections'
import type { Page } from '@/api/pagination'
import { listSecrets } from '@/api/secrets'
import { listSessions } from '@/api/sessions'
import { listSkillBundles } from '@/api/skill-bundles'
import type { NavCountKey } from '@/components/nav-items'

const PROJECT_READS: [NavCountKey, () => Promise<Page<unknown>>][] = [
  ['agents', () => listAgents(1, 1)],
  ['sessions', () => listSessions({}, 1, 1)],
  ['environments', () => listEnvironments(1, 1)],
  ['secrets', () => listSecrets(1, 1)],
  ['files', () => listFiles('project', 1, 1)],
]

const ORGANISATION_READS: [NavCountKey, () => Promise<Page<unknown>>][] = [
  ['mcpConnections', () => listMCPConnections(1, 1)],
  ['skillBundles', () => listSkillBundles(1, 1)],
]

/** How many of each thing the sidebar links to. Read again on a move to
 *  another section and after any write, since a session started from code
 *  changes a count too. A refused read leaves its number out. */
export function useNavCounts(projectId: string | null): Partial<Record<NavCountKey, number>> {
  const section = useLocation().pathname.split('/')[1]
  const [counts, setCounts] = useState<{ projectId: string | null; totals: Partial<Record<NavCountKey, number>> }>({ projectId, totals: {} })
  const [writes, setWrites] = useState(0)
  const readsSent = useRef(0)

  useEffect(() => {
    const onWrite = () => setWrites((count) => count + 1)
    window.addEventListener(PLATFORM_WRITTEN, onWrite)
    return () => window.removeEventListener(PLATFORM_WRITTEN, onWrite)
  }, [])

  useEffect(() => {
    const sent = ++readsSent.current
    const reads = projectId ? [...PROJECT_READS, ...ORGANISATION_READS] : ORGANISATION_READS
    void Promise.all(reads.map(([key, read]) => read().then((page) => [[key, page.total] as const], () => []))).then((found) => {
      if (sent === readsSent.current) setCounts({ projectId, totals: Object.fromEntries(found.flat()) })
    })
  }, [projectId, section, writes])

  return counts.projectId === projectId ? counts.totals : {}
}
