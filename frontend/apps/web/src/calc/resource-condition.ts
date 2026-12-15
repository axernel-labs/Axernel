import type { MCPAuthorization } from '@/api/mcp-authorizations'
import type { ModelProvider } from '@/api/model-providers'

type Condition = { type: string; reason: string; message: string; observedGeneration?: number }

/** What a condition reports: its reason, the word a status is derived from,
 *  and the platform's sentence behind it. */
export type ConditionReport = { reason: string; message: string }

// Condition types and the reasons reported before one is recorded
// (`internal/models/model_provider.go`, `internal/models/mcp_authorization.go`).
export const GATEWAY_SYNCED = 'GatewaySynced'
export const SYNC_PENDING = 'SyncPending'
export const SYNCED = 'Synced'
export const CREDENTIALS_VERIFIED = 'CredentialsVerified'
export const CREDENTIALS_PENDING = 'CredentialsPending'
export const READY = 'Ready'
export const VERIFICATION_PENDING = 'VerificationPending'
export const DISCOVERY_SUCCEEDED = 'DiscoverySucceeded'

function report(conditions: Condition[] | undefined, type: string, pending: ConditionReport, generation?: number): ConditionReport {
  const condition = conditions?.find((candidate) => candidate.type === type)
  if (!condition) return pending
  // A condition written for an older generation says nothing about this one.
  if (generation !== undefined && condition.observedGeneration !== undefined && condition.observedGeneration < generation) return pending
  return { reason: condition.reason, message: condition.message }
}

/** Whether the gateway has this provider's current configuration and key. */
export function modelProviderSync(provider: ModelProvider): ConditionReport {
  return report(provider.status.conditions, GATEWAY_SYNCED, { reason: SYNC_PENDING, message: 'Waiting for the gateway to take this provider.' }, provider.generation)
}

/** Whether the provider accepted the stored API key when the platform last checked it. */
export function modelProviderCredentials(provider: ModelProvider): ConditionReport {
  return report(provider.status.conditions, CREDENTIALS_VERIFIED, { reason: CREDENTIALS_PENDING, message: 'The API key has not been checked yet.' }, provider.generation)
}

/** Whether any provider is still waiting for the gateway to take it, or, once taken, for its API key to be checked. */
export function awaitingProviderChecks(providers: ModelProvider[]): boolean {
  return providers.some((provider) => {
    const sync = modelProviderSync(provider).reason
    return sync === SYNC_PENDING || (sync === SYNCED && modelProviderCredentials(provider).reason === CREDENTIALS_PENDING)
  })
}

/** Whether the stored credentials last listed the connection's tools. */
export function mcpAuthorizationReadiness(authorization: MCPAuthorization): ConditionReport {
  if (authorization.deletionTimestamp) {
    return { reason: 'Deleting', message: 'This authorization is being deleted.' }
  }
  return report(authorization.status.conditions, READY, { reason: VERIFICATION_PENDING, message: 'Not verified yet.' })
}
