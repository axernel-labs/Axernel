import { describe, expect, it } from 'vitest'
import { PricingCurrency } from '@/api/contract'
import {
  configuredModelProblem, emptyConfiguredModelDraft, LIMITS_OUT_OF_ORDER, toCreateConfiguredModel, TOKENS_NOT_WHOLE, type ConfiguredModelDraft,
} from './configured-model-draft'

const complete = (patch: Partial<ConfiguredModelDraft> = {}): ConfiguredModelDraft => ({
  ...emptyConfiguredModelDraft(),
  providerId: 'p1', modelId: 'deepseek/deepseek-v4.1-flash', name: 'DeepSeek flash', contextWindowLimit: '128000',
  pricing: { inputPerMillionTokens: '0.05', outputPerMillionTokens: '0.5', cacheReadPerMillionTokens: '', cacheWritePerMillionTokens: '' },
  ...patch,
})

describe('configuredModelProblem', () => {
  it('names the provider and every missing field at once', () => {
    expect(configuredModelProblem(emptyConfiguredModelDraft())).toBe(
      'Pick a model provider. Enter a model id, a name, a context window, an input price and an output price',
    )
  })

  it.each([['0'], ['12.5'], ['many']])('refuses a context window of %s', (contextWindowLimit) => {
    expect(configuredModelProblem(complete({ contextWindowLimit }))).toBe(TOKENS_NOT_WHOLE)
  })

  it.each([
    [{ maxOutputTokens: '200000' }],
    [{ maxOutputTokens: '4096', defaultMaxOutputTokens: '8192' }],
    [{ defaultMaxOutputTokens: '200000' }],
  ])('refuses limits out of order: %j', (patch) => {
    expect(configuredModelProblem(complete(patch))).toBe(LIMITS_OUT_OF_ORDER)
  })

  it('accepts a complete model', () => {
    expect(configuredModelProblem(complete({ maxOutputTokens: '8192', defaultMaxOutputTokens: '4096' }))).toBeNull()
  })
})

describe('toCreateConfiguredModel', () => {
  it('leaves out blank output limits and sends the capabilities as ticked', () => {
    expect(toCreateConfiguredModel(complete({ streaming: false }))).toEqual({
      providerId: 'p1', modelId: 'deepseek/deepseek-v4.1-flash', name: 'DeepSeek flash',
      spec: {
        contextWindowLimit: 128000, capabilities: { toolCalling: true, streaming: false },
        pricing: { currency: PricingCurrency.PRICING_CURRENCY_USD, inputPerMillionTokens: '0.05', outputPerMillionTokens: '0.5' },
      },
    })
  })
})
