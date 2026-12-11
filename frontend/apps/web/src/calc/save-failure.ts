import { APIErrorCode } from '@/api/contract'

/** Where a refused save is shown: a stale `baseVersion` asks for a reload, a
 *  taken name sits under the name field, anything else is the platform's own
 *  message beside the save. */
export type SaveFailure = { kind: 'conflict' } | { kind: 'name'; message: string } | { kind: 'request'; message: string }

export function saveFailure(error: unknown): SaveFailure {
  const message = error instanceof Error ? error.message : 'The platform refused the request'
  const code = typeof error === 'object' && error !== null && 'code' in error ? error.code : undefined
  if (code === APIErrorCode.conflict) return { kind: 'conflict' }
  if (code === APIErrorCode.already_exists) return { kind: 'name', message: 'That name is taken in this project. Choose another.' }
  return { kind: 'request', message }
}
