import { tokenizeJson, type JsonTokenKind } from '@/calc/json-tokens'

// The dedicated syntax palette (`--syntax-*`), not `--success`/`--info`/`--brand`:
// those tones already mean run state, brand voice or diagram data, and a
// token colour reusing one of them would read as one of those next to it.
const TOKEN_CLASS: Record<JsonTokenKind, string> = {
  text: '',
  key: 'text-syntax-key font-medium',
  string: 'text-syntax-string',
  number: 'text-syntax-number',
  literal: 'text-syntax-literal italic',
  punct: 'text-syntax-punct',
}

/**
 * The one JSON color scheme in the product, shared by the editable well
 * (`JsonEditor`) and the read-only one (`TextWell`): a tokenizer's read of
 * the text (`calc/json-tokens`), not a parse of it, so a fragment that is
 * not yet valid JSON still colors everything it recognizes.
 */
export function JsonHighlight({ value }: { value: string }) {
  return (
    <>
      {tokenizeJson(value).map((token, index) => (
        <span key={index} className={TOKEN_CLASS[token.kind]}>
          {token.text}
        </span>
      ))}
    </>
  )
}
