import { http, HttpResponse, type HttpHandler } from 'msw'
import { ModelAPIFormat, ModelProviderConditionStatus, ModelProviderOwner, type components } from '@/api/contract'
import { found, newId, notFound, NOW, now, pageOf, PREVIEW_MODEL_PROVIDER_ID, PREVIEW_ORG_ID } from '../respond'

type ModelProvider = components['schemas']['ModelProvider']
type CreateModelProviderRequest = components['schemas']['CreateModelProviderRequest']

const ready = {
  type: 'GatewaySynced', status: ModelProviderConditionStatus.True, observedGeneration: 1, lastTransitionTime: NOW, reason: 'Synced',
  message: 'Provider configuration synchronized with the gateway.',
}

export const previewModelProviders = (): ModelProvider[] => [
  {
    id: '1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c0f', owner: ModelProviderOwner.MODEL_PROVIDER_OWNER_PLATFORM, name: 'openrouter',
    apiFormat: ModelAPIFormat.openai_chat_completions, baseUrl: 'https://openrouter.ai/api/v1', generation: 1,
    status: { conditions: [ready] }, createdAt: NOW, updatedAt: NOW,
  },
  {
    id: PREVIEW_MODEL_PROVIDER_ID, owner: ModelProviderOwner.MODEL_PROVIDER_OWNER_ORGANISATION, orgId: PREVIEW_ORG_ID, name: 'OpenRouter',
    apiFormat: ModelAPIFormat.openai_chat_completions, baseUrl: 'https://openrouter.ai/api/v1', generation: 1,
    status: { conditions: [ready] }, createdAt: NOW, updatedAt: NOW,
  },
]

export function modelProviderHandlers(providers = previewModelProviders()): HttpHandler[] {
  const base = '/api/v1/organisations/:orgId/model-providers'
  return [
    http.get(base, ({ request }) => pageOf(providers, request)),
    http.post(base, async ({ params, request }) => {
      const { credentials: _credentials, ...input } = (await request.json()) as CreateModelProviderRequest
      const provider: ModelProvider = {
        ...input, id: newId(), owner: ModelProviderOwner.MODEL_PROVIDER_OWNER_ORGANISATION, orgId: String(params.orgId),
        generation: 1, status: { conditions: [ready] }, createdAt: now(), updatedAt: now(),
      }
      providers.push(provider)
      return HttpResponse.json(provider, { status: 201 })
    }),
    http.get(`${base}/:providerId`, ({ params }) => found(providers, params.providerId)),
    http.put(`${base}/:providerId`, async ({ params, request }) => {
      const provider = providers.find((candidate) => candidate.id === params.providerId)
      if (!provider) return notFound()
      Object.assign(provider, { ...((await request.json()) as { name: string }), generation: provider.generation + 1, updatedAt: now() })
      return HttpResponse.json(provider)
    }),
    http.put(`${base}/:providerId/credentials`, ({ params }) => found(providers, params.providerId)),
    http.delete(`${base}/:providerId`, ({ params }) => {
      const index = providers.findIndex((candidate) => candidate.id === params.providerId)
      if (index < 0) return notFound()
      providers.splice(index, 1)
      return new HttpResponse(null, { status: 202 })
    }),
  ]
}
