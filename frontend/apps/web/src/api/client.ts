import type { components } from './contract'
import { SESSION_EXPIRED } from '@/lib/auth-events'

type ErrorBody = Partial<components['schemas']['APIError']>

/** Fired after the platform accepted a write, so a count can read itself again. */
export const PLATFORM_WRITTEN = 'axernel-platform-written'

const REFRESH_PATH = '/api/v1/auth/refresh'

// A typed refusal from the platform. A status of undefined means the request
// never reached it (a network failure), which a screen needs to tell apart
// from a 401. `code` separates outcomes that share a status, such as
// `secret_in_use` and `conflict` on a 409. It is a plain string: the known
// values are `APIErrorCode`, and a newer server may send one this build lacks.
export class PlatformRequestError extends Error {
  constructor(
    message: string,
    readonly status?: number,
    readonly code?: string,
  ) {
    super(message)
  }
}

async function platformRequestErrorFromResponse(response: Response): Promise<PlatformRequestError> {
  const body = (await response.json().catch(() => undefined)) as ErrorBody | undefined
  return new PlatformRequestError(body?.message ?? 'The platform refused the request', response.status, body?.code)
}

export type PlatformFetchOptions = Omit<RequestInit, 'headers' | 'credentials'> & {
  headers?: Record<string, string>
  /** Sign in, sign up and the refresh itself: a 401 there is the answer, not
   *  an expired login session. */
  skipRefresh?: boolean
}

// The login session lives in HttpOnly cookies the backend sets on its own
// origin, so every request carries them and no token ever reaches this code.
async function send(path: string, { headers, skipRefresh: _, ...init }: PlatformFetchOptions): Promise<Response> {
  try {
    return await fetch(path, {
      ...init,
      credentials: 'include',
      headers: {
        Accept: 'application/json',
        // Every string body the app sends is JSON; a file upload is not a string.
        ...(typeof init.body === 'string' ? { 'Content-Type': 'application/json' } : {}),
        ...headers,
      },
    })
  } catch {
    throw new PlatformRequestError('Could not reach the platform')
  }
}

// One rotation at a time. The platform invalidates the old refresh token on
// every successful refresh, so a second concurrent rotation would present a
// token that is already dead and sign the person out.
let inFlightRefresh: Promise<void> | null = null

function refreshOnce(): Promise<void> {
  inFlightRefresh ??= send(REFRESH_PATH, { method: 'POST' })
    .then(async (response) => {
      if (!response.ok) throw await platformRequestErrorFromResponse(response)
    })
    .finally(() => {
      inFlightRefresh = null
    })
  return inFlightRefresh
}

/**
 * One request path for the whole app: cookies, one refresh and replay on a
 * 401, and the platform's error body turned into a `PlatformRequestError`.
 * Returns the raw response for a caller that reads its own body, such as an
 * event stream.
 */
export async function platformResponse(path: string, options: PlatformFetchOptions = {}): Promise<Response> {
  let response = await send(path, options)

  if (response.status === 401 && !options.skipRefresh) {
    // A refused refresh is not yet an expired login session: another tab may
    // have rotated the cookies first, which kills this tab's refresh token and
    // leaves a good login session behind. The replay is what tells them apart.
    const refreshed = await refreshOnce().then(
      () => true,
      () => false,
    )
    response = await send(path, options)
    // Only after a refused refresh: a 401 on the replay of a good one must not
    // sign the person out over a transient blip.
    if (response.status === 401 && !refreshed) {
      window.dispatchEvent(new Event(SESSION_EXPIRED))
      // The screen that asked shows this for the moment before sign-in takes over.
      throw new PlatformRequestError('Your sign-in has expired. Sign in again to continue.', response.status)
    }
  }

  if (!response.ok) throw await platformRequestErrorFromResponse(response)
  if (options.method && options.method !== 'GET') window.dispatchEvent(new Event(PLATFORM_WRITTEN))
  return response
}

/** `platformResponse` with the JSON body read. An empty body (a 204, or a
 *  202 that accepts work for later) reads as `undefined`. */
export async function platformFetch<T>(path: string, options: PlatformFetchOptions = {}): Promise<T> {
  const text = await (await platformResponse(path, options)).text()
  return (text ? JSON.parse(text) : undefined) as T
}
