import { http, HttpResponse, type HttpHandler } from 'msw'
import { ComputeProviderType, type components } from '@/api/contract'
import { found, newId, NOW, now, pageOf, PREVIEW_COMPUTE_PROVIDER_ID, PREVIEW_ORG_ID } from '../respond'

type ComputeProvider = components['schemas']['ComputeProvider']
type CreateComputeProviderRequest = components['schemas']['CreateComputeProviderRequest']

export const previewComputeProviders = (): ComputeProvider[] => [
  {
    id: PREVIEW_COMPUTE_PROVIDER_ID, orgId: PREVIEW_ORG_ID, name: 'Local Docker', type: ComputeProviderType.docker, preloadImages: false,
    configuration: { docker: { host: 'unix:///var/run/docker.sock' } }, createdAt: NOW, updatedAt: NOW,
  },
]

export function computeProviderHandlers(providers = previewComputeProviders()): HttpHandler[] {
  const base = '/api/v1/organisations/:orgId/compute-providers'
  return [
    http.get(base, ({ params, request }) => {
      const active = providers.filter((provider) => provider.orgId === params.orgId && !provider.deletionTimestamp)
      return pageOf(active, request)
    }),
    http.post(base, async ({ params, request }) => {
      const { credentials: _credentials, ...input } = (await request.json()) as CreateComputeProviderRequest
      const provider: ComputeProvider = { ...input, id: newId(), orgId: String(params.orgId), createdAt: now(), updatedAt: now() }
      providers.push(provider)
      return HttpResponse.json(provider, { status: 201 })
    }),
    http.get(`${base}/:providerId`, ({ params }) => found(providers, params.providerId)),
  ]
}
