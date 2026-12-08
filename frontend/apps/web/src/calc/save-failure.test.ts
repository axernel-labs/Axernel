import { describe, expect, it } from 'vitest'
import { APIErrorCode } from '@/api/contract'
import { saveFailure } from './save-failure'

function refusal(code: string, message: string): Error {
  return Object.assign(new Error(message), { code })
}

describe('saveFailure', () => {
  it.each([
    [APIErrorCode.conflict, { kind: 'conflict' }],
    [APIErrorCode.already_exists, { kind: 'name', message: 'That name is taken in this project. Choose another.' }],
    [APIErrorCode.invalid_configuration, { kind: 'request', message: 'outputSchema is not a valid schema' }],
  ])('places a %s refusal', (code, failure) => {
    expect(saveFailure(refusal(code, 'outputSchema is not a valid schema'))).toEqual(failure)
  })
})
