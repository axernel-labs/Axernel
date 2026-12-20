import { useState } from 'react'
import type { ConfiguredModel, ModelPricing } from '@/api/configured-models'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { pricingDraft, pricingProblem, toModelPricing } from '@/calc/pricing-draft'
import { missingSentence } from '@/calc/list-in-words'
import { DialogForm } from '@/components/shared/dialog-form'
import { PricingFields } from './pricing-fields'

/** Replaces a configured model's prices. Runs, including those already
 *  working, are charged at the new prices once the gateway has them. */
export function PricingDialog({
  model,
  onOpenChange,
  onSubmit,
}: {
  model: ConfiguredModel | null
  onOpenChange: (open: boolean) => void
  onSubmit: (model: ConfiguredModel, pricing: ModelPricing) => Promise<void>
}) {
  return (
    <Dialog open={model !== null} onOpenChange={onOpenChange}>
      <DialogContent size="form">
        {model && <PricingForm model={model} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />}
      </DialogContent>
    </Dialog>
  )
}

function PricingForm({
  model: opened,
  onSubmit,
  onCancel,
}: {
  model: ConfiguredModel
  onSubmit: (model: ConfiguredModel, pricing: ModelPricing) => Promise<void>
  onCancel: () => void
}) {
  const [model] = useState(opened)
  const [draft, setDraft] = useState(() => pricingDraft(model.spec.pricing))
  const problems = pricingProblem(draft)

  return (
    <DialogForm
      title={`Pricing for ${model.name}`}
      description="Prices are in USD per million tokens. Once the update takes effect, it also applies to runs in progress. New runs on this provider wait for the update."
      submitLabel="Save pricing"
      problem={missingSentence('Enter', problems.missing) ?? problems.invalid}
      onSubmit={() => onSubmit(model, toModelPricing(draft))}
      onCancel={onCancel}
    >
      <PricingFields value={draft} onChange={setDraft} />
    </DialogForm>
  )
}
