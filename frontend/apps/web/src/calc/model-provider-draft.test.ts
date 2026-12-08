import { describe, expect, it } from 'vitest'
import { ModelAPIFormat } from '@/api/contract'
import { BASE_URL_NOT_HTTP, emptyModelProviderDraft, modelProviderProblem, toNewModelProvider, type ModelProviderDraft } from './model-provider-draft'

const complete = (patch: Partial<ModelProviderDraft> = {}): ModelProviderDraft => ({
  name: ' openrouter ', apiFormat: ModelAPIFormat.openai_chat_completions, baseUrl: 'https://openrouter.ai/api/v1', apiKey: 'sk-1', ...patch,
})

describe('modelProviderProblem', () => {
  it('names every missing field of a new provider at once', () => {
    expect(modelProviderProblem(emptyModelProviderDraft(), 'create')).toBe('Enter a name, a base URL and an API key. Pick an API format')
  })

  it('refuses a base URL that is not http or https', () => {
    expect(modelProviderProblem(complete({ baseUrl: 'openrouter.ai' }), 'create')).toBe(BASE_URL_NOT_HTTP)
  })

  it('accepts a complete new provider', () => {
    expect(modelProviderProblem(complete(), 'create')).toBeNull()
  })

  it('lets an edit keep the stored key by leaving it blank', () => {
    expect(modelProviderProblem(complete({ apiKey: '' }), 'edit')).toBeNull()
  })

  it('still needs a name on an edit', () => {
    expect(modelProviderProblem(complete({ name: ' ' }), 'edit')).toBe('Enter a name')
  })
})

describe('toNewModelProvider', () => {
  it('trims the words and keeps the key exactly as typed', () => {
    expect(toNewModelProvider(complete({ apiKey: ' sk-1 ' }))).toEqual({
      name: 'openrouter', apiFormat: ModelAPIFormat.openai_chat_completions, baseUrl: 'https://openrouter.ai/api/v1', apiKey: ' sk-1 ',
    })
  })
})
