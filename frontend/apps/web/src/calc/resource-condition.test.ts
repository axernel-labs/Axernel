import { describe, expect, it } from 'vitest'
import { ModelAPIFormat, ModelProviderConditionStatus, ModelProviderOwner, MCPAuthorizationConditionStatus } from '@/api/contract'
import type { MCPAuthorization } from '@/api/mcp-authorizations'
import type { ModelProvider } from '@/api/model-providers'
import { GATEWAY_SYNCED, mcpAuthorizationReadiness, modelProviderSync, READY, SYNC_PENDING, VERIFICATION_PENDING } from './resource-condition'

const AT = '2026-12-01T09:00:00Z'

function provider(generation: number, synced?: { observedGeneration: number; reason: string }): ModelProvider {
  return {
    id: 'p1', owner: ModelProviderOwner.MODEL_PROVIDER_OWNER_ORGANISATION, name: 'openrouter', apiFormat: ModelAPIFormat.openai_chat_completions,
    baseUrl: 'https://openrouter.ai/api/v1', generation, createdAt: AT, updatedAt: AT,
    status: {
      conditions: synced
        ? [{ type: GATEWAY_SYNCED, status: ModelProviderConditionStatus.True, lastTransitionTime: AT, message: 'Synchronized.', ...synced }]
        : [],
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
  it('reports the Ready condition', () => {
    expect(mcpAuthorizationReadiness(authorization('DiscoveryFailed'))).toEqual({ reason: 'DiscoveryFailed', message: 'Refused.' })
  })

  it('reads as pending verification before one is recorded', () => {
    expect(mcpAuthorizationReadiness(authorization()).reason).toBe(VERIFICATION_PENDING)
  })
})
