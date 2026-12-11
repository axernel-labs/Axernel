import type { CreateSecretRequest, Secret, UpdateSecretRequest } from '@/api/secrets'

export type SecretRow = { key: string; value: string }
export type SecretDraft = { name: string; description: string; rows: SecretRow[] }

type Submit = { status: 'idle' } | { status: 'submitting' } | { status: 'failed'; message: string }

export type SecretDraftState = { draft: SecretDraft; submit: Submit }

export type SecretDraftAction =
  | { type: 'field changed'; field: 'name' | 'description'; value: string }
  | { type: 'rows changed'; rows: SecretRow[] }
  | { type: 'submit started' }
  | { type: 'submit failed'; message: string }

export const MISSING_NAME = 'Enter a name'
export const MISSING_VALUES = 'Add at least one key with a value'
export const HALF_A_ROW = 'Every row needs both a key and a value'
export const DUPLICATE_KEY = 'Each key can appear only once'

const IDLE: Submit = { status: 'idle' }

export const blankRow = (): SecretRow => ({ key: '', value: '' })

// A new secret starts with one row to type into; an edit starts with none,
// because values are never returned and no rows means "keep this version".
export function initialSecretDraft(secret?: Pick<Secret, 'name' | 'description'>): SecretDraftState {
  return { draft: { name: secret?.name ?? '', description: secret?.description ?? '', rows: secret ? [] : [blankRow()] }, submit: IDLE }
}

export function secretDraftReducer(state: SecretDraftState, action: SecretDraftAction): SecretDraftState {
  switch (action.type) {
    case 'field changed':
      return { draft: { ...state.draft, [action.field]: action.value }, submit: IDLE }
    case 'rows changed':
      return { draft: { ...state.draft, rows: action.rows }, submit: IDLE }
    case 'submit started':
      return { ...state, submit: { status: 'submitting' } }
    case 'submit failed':
      return { ...state, submit: { status: 'failed', message: action.message } }
  }
}

const isBlank = ({ key, value }: SecretRow) => key.trim() === '' && value === ''

const filledRows = (rows: SecretRow[]) => rows.filter((row) => !isBlank(row))

/** An edit may enter no rows to keep the current version; a new secret has none to keep. */
export function secretProblem({ draft }: SecretDraftState, mode: 'create' | 'edit'): string | null {
  if (!draft.name.trim()) return MISSING_NAME
  const rows = filledRows(draft.rows)
  if (rows.some(({ key, value }) => key.trim() === '' || value === '')) return HALF_A_ROW
  const keys = rows.map(({ key }) => key.trim())
  if (new Set(keys).size !== keys.length) return DUPLICATE_KEY
  if (mode === 'create' && rows.length === 0) return MISSING_VALUES
  return null
}

function secretData(rows: SecretRow[]): Record<string, string> {
  return Object.fromEntries(filledRows(rows).map(({ key, value }) => [key.trim(), value]))
}

export function toCreateSecret({ name, description, rows }: SecretDraft): CreateSecretRequest {
  return { name: name.trim(), description: description.trim(), data: secretData(rows) }
}

/** Entering any row saves a new version holding exactly those values, so
 *  `data` is sent only then. */
export function toUpdateSecret({ name, description, rows }: SecretDraft, baseVersion: number): UpdateSecretRequest {
  const input = { baseVersion, name: name.trim(), description: description.trim() }
  return filledRows(rows).length === 0 ? input : { ...input, data: secretData(rows) }
}
