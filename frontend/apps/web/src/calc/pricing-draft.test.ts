import { describe, expect, it } from 'vitest'
import { PricingCurrency } from '@/api/contract'
import { PRICE_NOT_A_DECIMAL, pricingDraft, pricingProblem, toModelPricing } from './pricing-draft'

describe('pricingProblem', () => {
  it('names the two required prices when they are blank', () => {
    expect(pricingProblem(pricingDraft()).missing).toEqual(['an input price', 'an output price'])
  })

  it.each(['0.3.0', '-1', '1e3', '$2'])('refuses %s as a price', (price) => {
    expect(pricingProblem({ ...pricingDraft(), inputPerMillionTokens: '1', outputPerMillionTokens: '2', cacheReadPerMillionTokens: price }).invalid).toBe(PRICE_NOT_A_DECIMAL)
  })
})

describe('toModelPricing', () => {
  it('sends US dollars and leaves out blank optional prices', () => {
    expect(toModelPricing({ ...pricingDraft(), inputPerMillionTokens: ' 0.30 ', outputPerMillionTokens: '1.20' })).toEqual({
      currency: PricingCurrency.PRICING_CURRENCY_USD, inputPerMillionTokens: '0.30', outputPerMillionTokens: '1.20',
    })
  })

  it('round-trips stored pricing through the draft', () => {
    const pricing = { currency: PricingCurrency.PRICING_CURRENCY_USD, inputPerMillionTokens: '3', outputPerMillionTokens: '15', cacheReadPerMillionTokens: '0.3' }
    expect(toModelPricing(pricingDraft(pricing))).toEqual(pricing)
  })
})
