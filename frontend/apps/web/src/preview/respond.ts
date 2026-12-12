import { HttpResponse } from 'msw'
import { APIErrorCode, type components } from '@/api/contract'
import type { Page } from '@/api/pagination'

/** Ids shared across fixtures, so a session's agent is an agent the agents
 *  handler serves. */
export const PREVIEW_ORG_ID = '0b9f1c52-6a7e-4d1f-9a43-2f6c1e8d0a01'
export const PREVIEW_PROJECT_ID = '5d2e7a10-3c4b-4f8e-8b1a-6e9d2c7f0b02'
export const PREVIEW_USER_ID = '9a1b2c3d-4e5f-4a6b-8c7d-0e1f2a3b4c03'

export const NOW = '2026-12-01T09:00:00Z'

/** One page of `items`, read from the request's own `page` and `pageSize`. */
export function pageOf<T>(items: T[], request: Request): Response {
  const url = new URL(request.url)
  const page = Math.max(1, Number(url.searchParams.get('page') ?? 1))
  const pageSize = Math.min(100, Math.max(1, Number(url.searchParams.get('page_size') ?? 30)))
  return HttpResponse.json<Page<T>>({
    items: items.slice((page - 1) * pageSize, page * pageSize),
    total: items.length,
    page,
    pageSize,
    // The platform answers an empty list with 0 pages, not 1.
    totalPages: Math.ceil(items.length / pageSize),
  })
}

// Plain `Response`s, so one resolver can answer a fixture or a refusal.
export function refused(status: number, code: APIErrorCode, message: string): Response {
  return HttpResponse.json<components['schemas']['APIError']>({ code, message }, { status })
}

export const notFound = (): Response => refused(404, APIErrorCode.not_found, 'Resource not found.')

/** The item with `id`, or a 404 the way the platform answers. */
export function found<T extends { id: string }>(items: T[], id: unknown): Response {
  const item = items.find((candidate) => candidate.id === id)
  return item ? HttpResponse.json(item) : notFound()
}

export const newId = () => crypto.randomUUID()
export const now = () => new Date().toISOString()

export const PREVIEW_MODEL_PROVIDER_ID = '1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c10'
export const PREVIEW_CONFIGURED_MODEL_ID = '2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d11'
export const PREVIEW_ENVIRONMENT_ID = '3c4d5e6f-7a8b-4c9d-8e1f-2a3b4c5d6e12'
export const PREVIEW_ENVIRONMENT_VERSION_ID = '4d5e6f7a-8b9c-4d0e-9f2a-3b4c5d6e7f13'
export const PREVIEW_AGENT_ID = '5e6f7a8b-9c0d-4e1f-8a3b-4c5d6e7f8a14'
export const PREVIEW_AGENT_VERSION_ID = '6f7a8b9c-0d1e-4f2a-9b4c-5d6e7f8a9b15'
export const PREVIEW_SESSION_ID = '7a8b9c0d-1e2f-4a3b-8c5d-6e7f8a9b0c16'
export const PREVIEW_RUN_ID = '8b9c0d1e-2f3a-4b4c-9d6e-7f8a9b0c1d17'
export const PREVIEW_COMPUTE_PROVIDER_ID = '9c0d1e2f-3a4b-4c5d-8e7f-8a9b0c1d2e18'
export const PREVIEW_PLATFORM_COMPUTE_PROVIDER_ID = 'a0d1e2f3-4b5c-4d6e-9f80-9b0c1d2e3f19'
export const PREVIEW_ARTIFACT_ID = 'c3d4e5f6-a7b8-4c9d-8e0f-2a3b4c5d6e21'
