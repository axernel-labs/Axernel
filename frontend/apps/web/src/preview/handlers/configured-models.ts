import { http, HttpResponse, type HttpHandler } from 'msw'
import { ConfiguredModelOwner, PricingCurrency, type components } from '@/api/contract'
import { found, newId, notFound, NOW, now, pageOf, PREVIEW_CONFIGURED_MODEL_ID, PREVIEW_MODEL_PROVIDER_ID } from '../respond'

type ConfiguredModel = components['schemas']['ConfiguredModel']
type CreateConfiguredModelRequest = components['schemas']['CreateConfiguredModelRequest']

export const previewConfiguredModels = (): ConfiguredModel[] => [
  {
    id: PREVIEW_CONFIGURED_MODEL_ID, owner: ConfiguredModelOwner.CONFIGURED_MODEL_OWNER_ORGANISATION, providerId: PREVIEW_MODEL_PROVIDER_ID,
    modelId: 'anthropic/claude-sonnet-5', name: 'Claude Sonnet',
    spec: {
      contextWindowLimit: 200000, maxOutputTokens: 64000,
      capabilities: { toolCalling: true, streaming: true },
      pricing: { currency: PricingCurrency.PRICING_CURRENCY_USD, inputPerMillionTokens: '3.00', outputPerMillionTokens: '15.00' },
    },
    createdAt: NOW, updatedAt: NOW,
  },
]

export function configuredModelHandlers(models = previewConfiguredModels()): HttpHandler[] {
  const base = '/api/v1/organisations/:orgId/configured-models'
  return [
    http.get(base, ({ request }) => pageOf(models, request)),
    http.post(base, async ({ request }) => {
      const input = (await request.json()) as CreateConfiguredModelRequest
      const model: ConfiguredModel = { ...input, id: newId(), owner: ConfiguredModelOwner.CONFIGURED_MODEL_OWNER_ORGANISATION, createdAt: now(), updatedAt: now() }
      models.push(model)
      return HttpResponse.json(model, { status: 201 })
    }),
    http.get(`${base}/:modelId`, ({ params }) => found(models, params.modelId)),
    http.put(`${base}/:modelId/pricing`, async ({ params, request }) => {
      const model = models.find((candidate) => candidate.id === params.modelId)
      if (!model) return notFound()
      model.spec = { ...model.spec, pricing: (await request.json()) as ConfiguredModel['spec']['pricing'] }
      return HttpResponse.json(model)
    }),
    http.delete(`${base}/:modelId`, ({ params }) => {
      const index = models.findIndex((candidate) => candidate.id === params.modelId)
      if (index < 0) return notFound()
      models.splice(index, 1)
      return new HttpResponse(null, { status: 204 })
    }),
  ]
}
