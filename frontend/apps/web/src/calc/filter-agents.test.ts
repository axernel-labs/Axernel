import { describe, expect, it } from 'vitest'
import type { Agent } from '@/api/agents'
import { filterAgents } from './filter-agents'

function agent(name: string, description = ''): Agent {
  return {
    id: name,
    projectId: 'project-1',
    name,
    description,
    currentVersion: {
      id: `${name}-1`,
      version: 1,
      configuredModelId: 'model-1',
      environmentVersionId: 'environment-version-1',
      spec: { instructions: '', outputSchema: {}, limits: { maxSteps: 1, timeoutMinutes: 1 }, skillBundles: [], mcpConnections: [], environmentSecrets: [], artifacts: [] },
      createdAt: '2026-12-01T09:00:00Z',
    },
    createdAt: '2026-12-01T09:00:00Z',
    updatedAt: '2026-12-01T09:00:00Z',
  }
}

describe('filterAgents', () => {
  const agents = [agent('ticket-summarizer'), agent('bug-triage', 'Labels new issues'), agent('release-notes')]
  const names = (query: string) => filterAgents(agents, query).map((a) => a.name)

  it('returns every agent when the query is blank', () => {
    expect(names('   ')).toHaveLength(3)
  })

  it.each([
    ['TICKET', ['ticket-summarizer']],
    ['issues', ['bug-triage']],
    ['nonexistent', []],
  ])('matches the name or description case-insensitively: %s', (query, expected) => {
    expect(names(query)).toEqual(expected)
  })
})
