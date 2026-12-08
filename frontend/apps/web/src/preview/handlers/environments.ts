import { http, HttpResponse, type HttpHandler } from 'msw'
import { APIErrorCode, EnvironmentOwner, type components } from '@/api/contract'
import { found, newId, notFound, NOW, now, pageOf, refused, PREVIEW_ENVIRONMENT_ID, PREVIEW_ENVIRONMENT_VERSION_ID } from '../respond'

type Environment = components['schemas']['Environment']
type CreateEnvironmentRequest = components['schemas']['CreateEnvironmentRequest']
type UpdateEnvironmentRequest = components['schemas']['UpdateEnvironmentRequest']
type EnvironmentVersion = components['schemas']['EnvironmentVersion']

export const previewEnvironments = (): Environment[] => [
  {
    id: PREVIEW_ENVIRONMENT_ID, owner: EnvironmentOwner.ENVIRONMENT_OWNER_PLATFORM, name: 'python', description: 'Python 3.13 with uv.',
    currentVersion: { id: PREVIEW_ENVIRONMENT_VERSION_ID, version: 1, spec: { image: 'ghcr.io/axernel/python:3.13', resources: { cpu: 1, memoryMiB: 2048 } }, createdAt: NOW },
    createdAt: NOW, updatedAt: NOW,
  },
]

export function environmentHandlers(environments = previewEnvironments()): HttpHandler[] {
  const base = '/api/v1/projects/:projectId/environments'
  const versions = new Map<string, EnvironmentVersion[]>(environments.map((environment) => [environment.id, [environment.currentVersion]]))
  return [
    http.get(base, ({ request }) => pageOf(environments, request)),
    http.post(base, async ({ params, request }) => {
      const input = (await request.json()) as CreateEnvironmentRequest
      const environment: Environment = {
        id: newId(), owner: EnvironmentOwner.ENVIRONMENT_OWNER_PROJECT, projectId: String(params.projectId), name: input.name,
        description: input.description ?? '', currentVersion: { id: newId(), version: 1, spec: input.spec, createdAt: now() },
        createdAt: now(), updatedAt: now(),
      }
      environments.push(environment)
      versions.set(environment.id, [environment.currentVersion])
      return HttpResponse.json(environment, { status: 201 })
    }),
    http.get(`${base}/:environmentId`, ({ params }) => found(environments, params.environmentId)),
    http.put(`${base}/:environmentId`, async ({ params, request }) => {
      const environment = environments.find((candidate) => candidate.id === params.environmentId)
      if (!environment) return notFound()
      if (environment.owner === EnvironmentOwner.ENVIRONMENT_OWNER_PLATFORM) return refused(403, APIErrorCode.forbidden, 'Platform environments cannot be updated.')
      const input = (await request.json()) as UpdateEnvironmentRequest
      if (input.baseVersion !== environment.currentVersion.version) return refused(409, APIErrorCode.conflict, 'The environment changed since baseVersion.')
      environment.currentVersion = { id: newId(), version: environment.currentVersion.version + 1, spec: input.spec, createdAt: now() }
      Object.assign(environment, { name: input.name, description: input.description, updatedAt: now() })
      versions.get(environment.id)!.push(environment.currentVersion)
      return HttpResponse.json(environment)
    }),
    http.get(`${base}/:environmentId/versions`, ({ params, request }) => {
      const list = versions.get(String(params.environmentId))
      return list ? pageOf(list, request) : notFound()
    }),
    http.get(`${base}/:environmentId/versions/:versionId`, ({ params }) => found(versions.get(String(params.environmentId)) ?? [], params.versionId)),
  ]
}
