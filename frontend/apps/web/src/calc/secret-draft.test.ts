import { describe, expect, it } from 'vitest'
import { DUPLICATE_KEY, HALF_A_ROW, initialSecretDraft, MISSING_NAME, MISSING_VALUES, secretProblem, toUpdateSecret, type SecretDraft } from './secret-draft'

function state(draft: Partial<SecretDraft>) {
  return { ...initialSecretDraft(), draft: { name: 'github', description: '', rows: [], ...draft } }
}

describe('secretProblem', () => {
  it.each<[string, Partial<SecretDraft>, string]>([
    ['a missing name', { name: ' ' }, MISSING_NAME],
    ['a key without a value', { rows: [{ key: 'token', value: '' }] }, HALF_A_ROW],
    ['a repeated key', { rows: [{ key: 'a', value: '1' }, { key: 'a', value: '2' }] }, DUPLICATE_KEY],
    ['a new secret with no values', { rows: [] }, MISSING_VALUES],
  ])('refuses %s', (_, draft, problem) => {
    expect(secretProblem(state(draft), 'create')).toBe(problem)
  })

  it('lets an edit keep the current version by entering no values', () => {
    expect(secretProblem(state({ rows: [] }), 'edit')).toBeNull()
  })
})

describe('toUpdateSecret', () => {
  it('sends no data when no value was entered, so no new version is saved', () => {
    expect(toUpdateSecret({ name: 'github', description: '', rows: [] }, 3)).toEqual({ baseVersion: 3, name: 'github', description: '' })
  })

  it('sends every entered value as the new version', () => {
    expect(toUpdateSecret({ name: 'github', description: '', rows: [{ key: ' token ', value: 'x' }] }, 3).data).toEqual({ token: 'x' })
  })
})
