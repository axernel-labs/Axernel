import { http, HttpResponse, type HttpHandler } from 'msw'
import { ComputeProviderOwner, ComputeProviderType, type components } from '@/api/contract'
import {
  found, newId, notFound, NOW, now, pageOf,
  PREVIEW_COMPUTE_PROVIDER_ID, PREVIEW_ORG_ID, PREVIEW_PLATFORM_COMPUTE_PROVIDER_ID,
} from '../respond'

type ComputeProvider = components['schemas']['ComputeProvider']
type CreateComputeProviderRequest = components['schemas']['CreateComputeProviderRequest']
type RenameComputeProviderRequest = components['schemas']['RenameComputeProviderRequest']

export const previewComputeProviders = (): ComputeProvider[] => [
  {
    id: PREVIEW_PLATFORM_COMPUTE_PROVIDER_ID, owner: ComputeProviderOwner.COMPUTE_PROVIDER_OWNER_PLATFORM, name: 'Built-in Docker', type: ComputeProviderType.docker, preloadImages: false,
    configuration: { docker: { host: 'unix:///var/run/docker.sock' } }, createdAt: NOW, updatedAt: NOW,
  },
  {
    id: PREVIEW_COMPUTE_PROVIDER_ID, owner: ComputeProviderOwner.COMPUTE_PROVIDER_OWNER_ORGANISATION, orgId: PREVIEW_ORG_ID, name: 'Local Docker', type: ComputeProviderType.docker, preloadImages: false,
    configuration: { docker: { host: 'unix:///var/run/docker.sock' } }, createdAt: NOW, updatedAt: NOW,
  },
]

/** A platform provider belongs to no organisation, so every organisation's
 *  list carries it. One owned by a different organisation stays out. */
const isVisibleTo = (provider: ComputeProvider, orgId: unknown) =>
  provider.owner === ComputeProviderOwner.COMPUTE_PROVIDER_OWNER_PLATFORM || provider.orgId === orgId

export function computeProviderHandlers(providers = previewComputeProviders()): HttpHandler[] {
  const base = '/api/v1/organisations/:orgId/compute-providers'
  return [
    http.get(base, ({ params, request }) => {
      const active = providers.filter((provider) => isVisibleTo(provider, params.orgId) && !provider.deletionTimestamp)
      return pageOf(active, request)
    }),
    http.post(base, async ({ params, request }) => {
      const { credentials: _credentials, ...input } = (await request.json()) as CreateComputeProviderRequest
      const provider: ComputeProvider = { ...input, id: newId(), owner: ComputeProviderOwner.COMPUTE_PROVIDER_OWNER_ORGANISATION, orgId: String(params.orgId), createdAt: now(), updatedAt: now() }
      providers.push(provider)
      return HttpResponse.json(provider, { status: 201 })
    }),
    http.get(`${base}/:providerId`, ({ params }) => found(providers, params.providerId)),
    http.put(`${base}/:providerId`, async ({ params, request }) => {
      const provider = providers.find((item) => item.id === params.providerId && item.orgId === params.orgId)
      if (!provider || provider.deletionTimestamp) return notFound()
      const { name } = (await request.json()) as RenameComputeProviderRequest
      Object.assign(provider, { name, updatedAt: now() })
      return HttpResponse.json(provider)
    }),
    http.put(`${base}/:providerId/credentials`, ({ params }) => found(providers, params.providerId)),
  ]
}
