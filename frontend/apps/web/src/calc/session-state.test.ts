import { describe, expect, it } from 'vitest'
import { SessionRequiredActionType, SessionState } from '@/api/contract'
import { closeAction, composerState } from './session-state'

const questions = [{ id: 'q1', prompt: 'Which year?' }]
const inputRequest = { type: SessionRequiredActionType.SESSION_REQUIRED_ACTION_TYPE_INPUT_REQUEST, inputRequest: { runId: 'run-1', questions } }

describe('composerState', () => {
  it.each([
    [SessionState.SESSION_STATE_IDLE, { kind: 'input' }],
    [SessionState.SESSION_STATE_RUNNING, { kind: 'locked' }],
    [SessionState.SESSION_STATE_CLOSED, { kind: 'closed' }],
    ['archived', { kind: 'none' }],
  ])('a %s session gets %o', (state, expected) => {
    expect(composerState({ state, requiredActions: [] })).toEqual(expected)
  })

  it('answers the input request a session is waiting on', () => {
    expect(composerState({ state: SessionState.SESSION_STATE_REQUIRES_ACTION, requiredActions: [inputRequest] })).toEqual({ kind: 'reply', runId: 'run-1', questions })
  })

  it('skips a required action of a type it does not know', () => {
    expect(composerState({ state: SessionState.SESSION_STATE_REQUIRES_ACTION, requiredActions: [{ type: 'approval' }] })).toEqual({ kind: 'input' })
  })
})

describe('closeAction', () => {
  it.each([
    [SessionState.SESSION_STATE_IDLE, 'available'],
    [SessionState.SESSION_STATE_REQUIRES_ACTION, 'available'],
    [SessionState.SESSION_STATE_RUNNING, 'blocked'],
    [SessionState.SESSION_STATE_CLOSED, 'absent'],
  ])('a %s session has close %s', (state, expected) => {
    expect(closeAction(state)).toBe(expected)
  })
})
