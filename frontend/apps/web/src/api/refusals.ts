import { APIErrorCode } from './contract'
import { PlatformRequestError } from './client'

/** Refusals a person can act on, by `APIErrorCode`, in words that say what to
 *  do next. A function builds on the platform's own sentence. */
export type Refusals = Partial<Record<string, string | ((platformMessage: string) => string)>>

/** `request`, with a refusal listed in `refusals` reworded and every other error untouched. */
export async function withRefusals<T>(request: Promise<T>, refusals: Refusals): Promise<T> {
  try {
    return await request
  } catch (error) {
    const refusal = error instanceof PlatformRequestError && error.code ? refusals[error.code] : undefined
    if (!refusal) throw error
    const { status, code, message } = error as PlatformRequestError
    throw new PlatformRequestError(typeof refusal === 'string' ? refusal : refusal(message), status, code)
  }
}

/** The platform said the thing asked for does not exist, or is not this account's to see. */
export function isNotFound(error: unknown): boolean {
  return error instanceof PlatformRequestError && error.code === APIErrorCode.not_found
}

/** `request`'s answer, or `null` when this account's role may not see it. */
export async function unlessForbidden<T>(request: Promise<T>): Promise<T | null> {
  try {
    return await request
  } catch (error) {
    if (refusedWith(error, APIErrorCode.forbidden)) return null
    throw error
  }
}

/** Whether the platform refused with `code`, for a screen that answers one refusal differently. */
export function refusedWith(error: unknown, code: APIErrorCode): boolean {
  return error instanceof PlatformRequestError && error.code === code
}
