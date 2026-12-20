import { http, HttpResponse, type HttpHandler } from 'msw'
import { AgentHarness, APIErrorCode, type components } from '@/api/contract'
import {
  found, newId, notFound, NOW, now, pageOf, refused, PREVIEW_AGENT_ID, PREVIEW_AGENT_VERSION_ID, PREVIEW_CONFIGURED_MODEL_ID,
  PREVIEW_ENVIRONMENT_VERSION_ID, PREVIEW_PROJECT_ID,
} from '../respond'

type Agent = components['schemas']['Agent']
type CreateAgentRequest = components['schemas']['CreateAgentRequest']
type UpdateAgentRequest = components['schemas']['UpdateAgentRequest']
type AgentVersion = components['schemas']['AgentVersion']

export const previewAgents = (): Agent[] => [
  {
    id: PREVIEW_AGENT_ID, projectId: PREVIEW_PROJECT_ID, name: 'release-notes', description: 'Drafts release notes from merged pull requests.',
    currentVersion: {
      id: PREVIEW_AGENT_VERSION_ID, version: 1, configuredModelId: PREVIEW_CONFIGURED_MODEL_ID, environmentVersionId: PREVIEW_ENVIRONMENT_VERSION_ID,
      spec: {
        harness: AgentHarness.pi,
        instructions: 'Summarise the merged pull requests into release notes.',
        outputSchema: { type: 'object', properties: { summary: { type: 'string' } }, required: ['summary'] },
        skillBundles: [], mcpConnections: [], environmentSecrets: [], artifacts: [], limits: { maxSteps: 50, timeoutMinutes: 15 },
      },
      createdAt: NOW,
    },
    createdAt: NOW, updatedAt: NOW,
  },
]

export function agentHandlers(agents = previewAgents()): HttpHandler[] {
  const base = '/api/v1/projects/:projectId/agents'
  const versions = new Map<string, AgentVersion[]>(agents.map((agent) => [agent.id, [agent.currentVersion]]))
  return [
    http.get(base, ({ request }) => pageOf(agents, request)),
    http.post(base, async ({ params, request }) => {
      const input = (await request.json()) as CreateAgentRequest
      const { skillBundles = [], mcpConnections = [], environmentSecrets = [], artifacts = [], ...spec } = input.spec
      const agent: Agent = {
        id: newId(), projectId: String(params.projectId), name: input.name, description: input.description ?? '',
        currentVersion: {
          id: newId(), version: 1, configuredModelId: input.configuredModelId, environmentVersionId: input.environmentVersionId,
          spec: {
            ...spec, mcpConnections, artifacts,
            skillBundles: skillBundles.map((bundle) => ({ name: bundle.name, version: bundle.version ?? 1 })),
            environmentSecrets: environmentSecrets.map((secret) => ({ ...secret, version: secret.version ?? 1 })),
          },
          createdAt: now(),
        },
        createdAt: now(), updatedAt: now(),
      }
      agents.push(agent)
      versions.set(agent.id, [agent.currentVersion])
      return HttpResponse.json(agent, { status: 201 })
    }),
    http.get(`${base}/:agentId`, ({ params }) => found(agents, params.agentId)),
    http.put(`${base}/:agentId`, async ({ params, request }) => {
      const agent = agents.find((candidate) => candidate.id === params.agentId)
      if (!agent) return notFound()
      const input = (await request.json()) as UpdateAgentRequest
      if (input.baseVersion !== agent.currentVersion.version) return refused(409, APIErrorCode.conflict, 'The agent changed since baseVersion.')
      const { baseVersion: _, name, description, configuredModelId, environmentVersionId, spec } = input
      agent.currentVersion = { id: newId(), version: agent.currentVersion.version + 1, configuredModelId, environmentVersionId, spec, createdAt: now() }
      Object.assign(agent, { name, description, updatedAt: now() })
      versions.get(agent.id)!.push(agent.currentVersion)
      return HttpResponse.json(agent)
    }),
    http.get(`${base}/:agentId/versions`, ({ params, request }) => {
      const list = versions.get(String(params.agentId))
      return list ? pageOf(list, request) : notFound()
    }),
    http.get(`${base}/:agentId/versions/:versionId`, ({ params }) => found(versions.get(String(params.agentId)) ?? [], params.versionId)),
  ]
}
