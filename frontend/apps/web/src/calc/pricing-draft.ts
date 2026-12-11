import { PricingCurrency } from '@/api/contract'
import type { ModelPricing } from '@/api/configured-models'

type PriceKey = Exclude<keyof ModelPricing, 'currency'>

/** In form order. Input and output are required by the API; a blank cache
 *  read is charged at the input price. */
export const PRICES: { key: PriceKey; label: string; required: boolean }[] = [
  { key: 'inputPerMillionTokens', label: 'Input', required: true },
  { key: 'outputPerMillionTokens', label: 'Output', required: true },
  { key: 'cacheReadPerMillionTokens', label: 'Cache read', required: false },
  { key: 'cacheWritePerMillionTokens', label: 'Cache write', required: false },
]

export type PricingDraft = Record<PriceKey, string>

export const PRICE_NOT_A_DECIMAL = 'Each price must be a number of dollars, such as 0.30'

// The API's own pattern for a decimal price.
const DECIMAL = /^[0-9]+(\.[0-9]+)?$/

export function pricingDraft(pricing?: ModelPricing): PricingDraft {
  return Object.fromEntries(PRICES.map(({ key }) => [key, pricing?.[key] ?? ''])) as PricingDraft
}

/** The words for what is wrong, or null. Missing prices name themselves. */
export function pricingProblem(draft: PricingDraft): { missing: string[]; invalid: string | null } {
  const missing = PRICES.filter(({ key, required }) => required && !draft[key].trim()).map(({ label }) => `an ${label.toLowerCase()} price`)
  const invalid = PRICES.some(({ key }) => draft[key].trim() && !DECIMAL.test(draft[key].trim())) ? PRICE_NOT_A_DECIMAL : null
  return { missing, invalid }
}

export function toModelPricing(draft: PricingDraft): ModelPricing {
  const prices = Object.fromEntries(PRICES.filter(({ key }) => draft[key].trim()).map(({ key }) => [key, draft[key].trim()]))
  return { currency: PricingCurrency.PRICING_CURRENCY_USD, ...prices } as ModelPricing
}

/** "$0.30 / $1.20", input over output per million tokens. */
export function priceInOut(pricing: ModelPricing): string {
  return `$${pricing.inputPerMillionTokens} / $${pricing.outputPerMillionTokens}`
}
