import type { ModelAPIFormat } from '@/api/contract'
import type { NewModelProvider } from '@/api/model-providers'
import { isHttpUrl } from './form-rules'
import { missingSentence } from './list-in-words'

export type ModelProviderDraft = { name: string; apiFormat: ModelAPIFormat | ''; baseUrl: string; apiKey: string }

export const BASE_URL_NOT_HTTP = 'The base URL must start with http:// or https://'

export const emptyModelProviderDraft = (): ModelProviderDraft => ({ name: '', apiFormat: '', baseUrl: '', apiKey: '' })

/** A new provider needs every field. An edit changes the name and may leave
 *  the key blank to keep the stored one. */
export function modelProviderProblem(draft: ModelProviderDraft, mode: 'create' | 'edit'): string | null {
  if (mode === 'edit') return missingSentence('Enter', draft.name.trim() ? [] : ['a name'])
  const missing = missingSentence('Enter', [
    ...(draft.name.trim() ? [] : ['a name']),
    ...(draft.baseUrl.trim() ? [] : ['a base URL']),
    ...(draft.apiKey ? [] : ['an API key']),
  ])
  const unpicked = draft.apiFormat ? null : 'Pick an API format'
  if (missing || unpicked) return [missing, unpicked].filter(Boolean).join('. ')
  return isHttpUrl(draft.baseUrl) ? null : BASE_URL_NOT_HTTP
}

export function toNewModelProvider(draft: ModelProviderDraft): NewModelProvider {
  return { name: draft.name.trim(), apiFormat: draft.apiFormat as ModelAPIFormat, baseUrl: draft.baseUrl.trim(), apiKey: draft.apiKey }
}
