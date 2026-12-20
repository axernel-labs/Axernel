import { describe, expect, it } from 'vitest'
import { SessionState } from '@/api/contract'
import { NEEDS_REPLY, statusVariant, statusWord } from './status-variant'

describe('statusVariant', () => {
  it('reads a run pending or cancelled as neutral, mid-flight as info, completed as ready and failed as an error', () => {
    expect(['Pending', 'Preparing', 'Running', 'Publishing', 'Completed', 'Failed', 'Cancelled'].map((phase) => statusVariant('run', phase))).toEqual([
      'neutral',
      'info',
      'info',
      'info',
      'ready',
      'error',
      'neutral',
    ])
  })

  it('reads a session idle as ready, running as info, requires_action in the warn tier and closed as neutral', () => {
    expect(['idle', 'running', 'requires_action', 'closed'].map((state) => statusVariant('session', state))).toEqual(['ready', 'info', 'pending', 'neutral'])
  })

  it('reads a model provider synced as ready, waiting in the warn tier and failed or rejected as an error', () => {
    expect(['Synced', 'SyncPending', 'SyncFailed', 'SyncRejected'].map((reason) => statusVariant('modelProvider', reason))).toEqual(['ready', 'pending', 'error', 'error'])
  })

  it('reads a model provider key accepted as ready, rejected as an error, waiting in the warn tier and unchecked as neutral', () => {
    expect(
      ['CredentialsAccepted', 'CredentialsRejected', 'CredentialsCheckRetrying', 'CredentialsUnchecked', 'CredentialsPending'].map((reason) => statusVariant('modelProviderCredentials', reason)),
    ).toEqual(['ready', 'error', 'pending', 'neutral', 'pending'])
  })

  it('reads an MCP authorization that listed tools as ready, one waiting on consent or a check in the warn tier and a failed one as an error', () => {
    expect(
      ['DiscoverySucceeded', 'VerificationPending', 'AwaitingConsent', 'ConsentExpired', 'ConsentFailed', 'DiscoveryFailed'].map((reason) => statusVariant('mcpAuthorization', reason)),
    ).toEqual(['ready', 'pending', 'pending', 'error', 'error', 'error'])
  })

  it('reads an empty state as neutral and a word it does not know as info', () => {
    expect([statusVariant('run', ''), statusVariant('run', 'Paused')]).toEqual(['neutral', 'info'])
  })
})

it('says a session waiting on someone needs a reply', () => {
  expect(statusWord('session', SessionState.SESSION_STATE_REQUIRES_ACTION)).toBe(NEEDS_REPLY)
})
