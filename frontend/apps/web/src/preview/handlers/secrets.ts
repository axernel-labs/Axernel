import { http, HttpResponse, type HttpHandler } from 'msw'
import type { components } from '@/api/contract'
import { found, newId, NOW, now, pageOf, PREVIEW_PROJECT_ID } from '../respond'

type Secret = components['schemas']['Secret']
type CreateSecretRequest = components['schemas']['CreateSecretRequest']
type UpdateSecretRequest = components['schemas']['UpdateSecretRequest']
type SecretVersion = components['schemas']['SecretVersion']

export const previewSecrets = (): Secret[] => [
  {
    id: 'a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c19', projectId: PREVIEW_PROJECT_ID, name: 'github', description: 'Read access to the release repository.',
    currentVersion: { id: 'b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d20', version: 1, keys: ['token'], createdAt: NOW }, createdAt: NOW, updatedAt: NOW,
  },
]

export function secretHandlers(secrets = previewSecrets()): HttpHandler[] {
  const base = '/api/v1/projects/:projectId/secrets'
  const versions = new Map<string, SecretVersion[]>(secrets.map((secret) => [secret.id, [secret.currentVersion]]))
  return [
    http.get(base, ({ request }) => pageOf(secrets, request)),
    http.post(base, async ({ params, request }) => {
      const input = (await request.json()) as CreateSecretRequest
      const secret: Secret = {
        id: newId(), projectId: String(params.projectId), name: input.name, description: input.description ?? '',
        currentVersion: { id: newId(), version: 1, keys: Object.keys(input.data).sort(), createdAt: now() }, createdAt: now(), updatedAt: now(),
      }
      secrets.push(secret)
      versions.set(secret.id, [secret.currentVersion])
      return HttpResponse.json(secret, { status: 201 })
    }),
    http.get(`${base}/:secretId`, ({ params }) => found(secrets, params.secretId)),
    http.put(`${base}/:secretId`, async ({ params, request }) => {
      const secret = secrets.find((candidate) => candidate.id === params.secretId)
      if (!secret) return found(secrets, params.secretId)
      const input = (await request.json()) as UpdateSecretRequest
      Object.assign(secret, { name: input.name, description: input.description, updatedAt: now() })
      if (input.data) {
        secret.currentVersion = { id: newId(), version: secret.currentVersion.version + 1, keys: Object.keys(input.data).sort(), createdAt: now() }
        versions.get(secret.id)!.push(secret.currentVersion)
      }
      return HttpResponse.json(secret)
    }),
    http.get(`${base}/:secretId/versions`, ({ params, request }) => pageOf(versions.get(String(params.secretId)) ?? [], request)),
    http.delete(`${base}/:secretId`, ({ params }) => {
      secrets.splice(secrets.findIndex((candidate) => candidate.id === params.secretId), 1)
      return new HttpResponse(null, { status: 204 })
    }),
  ]
}
