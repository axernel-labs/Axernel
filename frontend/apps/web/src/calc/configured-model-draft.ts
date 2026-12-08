import type { CreateConfiguredModelRequest } from '@/api/configured-models'
import { wholeNumber } from './form-rules'
import { missingSentence } from './list-in-words'
import { pricingDraft, pricingProblem, toModelPricing, type PricingDraft } from './pricing-draft'

export type ConfiguredModelDraft = {
  providerId: string
  modelId: string
  name: string
  contextWindowLimit: string
  maxOutputTokens: string
  defaultMaxOutputTokens: string
  toolCalling: boolean
  streaming: boolean
  pricing: PricingDraft
}

export const TOKENS_NOT_WHOLE = 'Token limits must be whole numbers of at least 1'
export const LIMITS_OUT_OF_ORDER = 'The default output limit cannot exceed the output ceiling, and neither can exceed the context window'

export const emptyConfiguredModelDraft = (): ConfiguredModelDraft => ({
  providerId: '', modelId: '', name: '', contextWindowLimit: '', maxOutputTokens: '', defaultMaxOutputTokens: '',
  toolCalling: true, streaming: true, pricing: pricingDraft(),
})

function limits(draft: ConfiguredModelDraft) {
  return {
    context: wholeNumber(draft.contextWindowLimit, 1),
    max: wholeNumber(draft.maxOutputTokens, 1),
    fallback: wholeNumber(draft.defaultMaxOutputTokens, 1),
  }
}

export function configuredModelProblem(draft: ConfiguredModelDraft): string | null {
  const prices = pricingProblem(draft.pricing)
  const missing = missingSentence('Enter', [
    ...(draft.modelId.trim() ? [] : ['a model id']),
    ...(draft.name.trim() ? [] : ['a name']),
    ...(draft.contextWindowLimit.trim() ? [] : ['a context window']),
    ...prices.missing,
  ])
  const unpicked = draft.providerId ? null : 'Pick a model provider'
  if (missing || unpicked) return [unpicked, missing].filter(Boolean).join('. ')
  const { context, max, fallback } = limits(draft)
  if ([context, max, fallback].some((value) => Number.isNaN(value))) return TOKENS_NOT_WHOLE
  const ceiling = Math.min(context!, max ?? context!)
  if ((max !== null && max > context!) || (fallback !== null && fallback > ceiling)) return LIMITS_OUT_OF_ORDER
  return prices.invalid
}

export function toCreateConfiguredModel(draft: ConfiguredModelDraft): CreateConfiguredModelRequest {
  const { context, max, fallback } = limits(draft)
  return {
    providerId: draft.providerId,
    modelId: draft.modelId.trim(),
    name: draft.name.trim(),
    spec: {
      contextWindowLimit: context!,
      ...(max !== null ? { maxOutputTokens: max } : {}),
      ...(fallback !== null ? { defaultMaxOutputTokens: fallback } : {}),
      capabilities: { toolCalling: draft.toolCalling, streaming: draft.streaming },
      pricing: toModelPricing(draft.pricing),
    },
  }
}
