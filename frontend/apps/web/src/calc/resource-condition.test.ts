import { describe, expect, it } from 'vitest'
import { ModelAPIFormat, ModelProviderConditionStatus, ModelProviderOwner, MCPAuthorizationConditionStatus } from '@/api/contract'
import type { MCPAuthorization } from '@/api/mcp-authorizations'
import type { ModelProvider } from '@/api/model-providers'
import { awaitingProviderChecks, CREDENTIALS_PENDING, CREDENTIALS_VERIFIED, GATEWAY_SYNCED, mcpAuthorizationReadiness, modelProviderCredentials, modelProviderSync, READY, SYNC_PENDING, VERIFICATION_PENDING } from './resource-condition'

const AT = '2026-12-01T09:00:00Z'

type Reported = { observedGeneration: number; reason: string }

function provider(generation: number, synced?: Reported, credentials?: Reported): ModelProvider {
  return {
    id: 'p1', owner: ModelProviderOwner.MODEL_PROVIDER_OWNER_ORGANISATION, name: 'openrouter', apiFormat: ModelAPIFormat.openai_chat_completions,
    baseUrl: 'https://openrouter.ai/api/v1', generation, createdAt: AT, updatedAt: AT,
    status: {
      conditions: [
        ...(synced ? [{ type: GATEWAY_SYNCED, status: ModelProviderConditionStatus.True, lastTransitionTime: AT, message: 'Synchronized.', ...synced }] : []),
        ...(credentials ? [{ type: CREDENTIALS_VERIFIED, status: ModelProviderConditionStatus.False, lastTransitionTime: AT, message: 'Rejected.', ...credentials }] : []),
      ],
    },
  }
}

function authorization(reason?: string): MCPAuthorization {
  return {
    id: 'a1', projectId: 'pr1', connectionId: 'c1', name: 'release bot', createdAt: AT, updatedAt: AT,
    status: { conditions: reason ? [{ type: READY, status: MCPAuthorizationConditionStatus.False, lastTransitionTime: AT, reason, message: 'Refused.' }] : [] },
  }
}

describe('modelProviderSync', () => {
  it('reports the gateway condition written for the current generation', () => {
    expect(modelProviderSync(provider(2, { observedGeneration: 2, reason: 'Synced' }))).toEqual({ reason: 'Synced', message: 'Synchronized.' })
  })

  it('reads as pending before the gateway has reported anything', () => {
    expect(modelProviderSync(provider(1)).reason).toBe(SYNC_PENDING)
  })

  it('reads as pending while the condition describes an older generation', () => {
    expect(modelProviderSync(provider(3, { observedGeneration: 2, reason: 'Synced' })).reason).toBe(SYNC_PENDING)
  })
})

describe('mcpAuthorizationReadiness', () => {
  it('treats a verified authorization as unavailable once deletion starts', () => {
    const deleting = { ...authorization('DiscoverySucceeded'), deletionTimestamp: AT }
    expect(mcpAuthorizationReadiness(deleting).reason).toBe('Deleting')
  })

  it('reports the Ready condition', () => {
    expect(mcpAuthorizationReadiness(authorization('DiscoveryFailed'))).toEqual({ reason: 'DiscoveryFailed', message: 'Refused.' })
  })

  it('reads as pending verification before one is recorded', () => {
    expect(mcpAuthorizationReadiness(authorization()).reason).toBe(VERIFICATION_PENDING)
  })
})

describe('modelProviderCredentials', () => {
  it('reports the key check written for the current generation', () => {
    expect(modelProviderCredentials(provider(1, undefined, { observedGeneration: 1, reason: 'CredentialsRejected' }))).toEqual({ reason: 'CredentialsRejected', message: 'Rejected.' })
  })

  it('reports pending until the key is checked for the current generation', () => {
    expect(modelProviderCredentials(provider(2, undefined, { observedGeneration: 1, reason: 'CredentialsRejected' })).reason).toBe(CREDENTIALS_PENDING)
  })
})

describe('awaitingProviderChecks', () => {
  const synced = { observedGeneration: 1, reason: 'Synced' }
  it.each([
    ['a provider the gateway has not reported on', [provider(1)], true],
    ['a provider whose sync is pending', [provider(1, { observedGeneration: 1, reason: SYNC_PENDING })], true],
    ['a provider synced for an older generation', [provider(2, synced)], true],
    ['a synced provider whose key is not checked yet', [provider(1, synced)], true],
    ['a synced provider whose key was rejected', [provider(1, synced, { observedGeneration: 1, reason: 'CredentialsRejected' })], false],
    ['a provider the gateway rejected', [provider(1, { observedGeneration: 1, reason: 'SyncRejected' })], false],
    ['no providers', [], false],
  ])('for %s, returns %s', (_case, providers, expected) => {
    expect(awaitingProviderChecks(providers)).toBe(expected)
  })
})
