import { FieldGrid, FieldShell } from '@/components/branded'
import { Input } from '@/components/ui/input'
import { PRICES, type PricingDraft } from '@/calc/pricing-draft'

/** The four prices, US dollars per million tokens, two to a row. */
export function PricingFields({ value, onChange }: { value: PricingDraft; onChange: (value: PricingDraft) => void }) {
  return (
    <FieldGrid>
      {PRICES.map(({ key, label, required }) => (
        <FieldShell key={key} span={1} label={label} htmlFor={`price-${key}`} required={required}>
          <Input
            id={`price-${key}`}
            inputMode="decimal"
            placeholder="0.30"
            className="font-mono tabular-nums"
            value={value[key]}
            onChange={(event) => onChange({ ...value, [key]: event.target.value })}
          />
        </FieldShell>
      ))}
    </FieldGrid>
  )
}
