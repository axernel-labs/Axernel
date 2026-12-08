import { SessionRequiredActionType, SessionState, type components } from '@/api/contract'

type Session = components['schemas']['Session']
type RunQuestion = components['schemas']['RunQuestion']

/** What stands at the head of the session's timeline, from the session's own
 *  state, never the last run's. An unknown state gets nothing to send with. */
export type ComposerState =
  | { kind: 'input' }
  | { kind: 'locked' }
  | { kind: 'reply'; runId: string; questions: RunQuestion[] }
  | { kind: 'closed' }
  | { kind: 'none' }

/** The input request the session is waiting on, if any. Required actions of a
 *  type this console does not know are skipped, as the API asks. */
export function pendingInputRequest(session: Pick<Session, 'requiredActions'>): components['schemas']['SessionInputRequest'] | null {
  return session.requiredActions.find((action) => action.type === SessionRequiredActionType.SESSION_REQUIRED_ACTION_TYPE_INPUT_REQUEST)?.inputRequest ?? null
}

export function composerState(session: Pick<Session, 'state' | 'requiredActions'>): ComposerState {
  switch (session.state) {
    case SessionState.SESSION_STATE_IDLE:
      return { kind: 'input' }
    case SessionState.SESSION_STATE_RUNNING:
      return { kind: 'locked' }
    case SessionState.SESSION_STATE_REQUIRES_ACTION: {
      const request = pendingInputRequest(session)
      return request ? { kind: 'reply', runId: request.runId, questions: request.questions } : { kind: 'input' }
    }
    case SessionState.SESSION_STATE_CLOSED:
      return { kind: 'closed' }
    default:
      return { kind: 'none' }
  }
}

export const CLOSE_BLOCKED_WHILE_RUNNING = 'A run is still working. Cancel it or wait for it to finish first.'

/** Close is offered on an open session, shown disabled while a run works
 *  (the platform refuses that close) and gone once the session is closed. */
export function closeAction(state: string): 'available' | 'blocked' | 'absent' {
  if (state === SessionState.SESSION_STATE_CLOSED) return 'absent'
  if (state === SessionState.SESSION_STATE_RUNNING) return 'blocked'
  return 'available'
}

/** The states the list can be narrowed to, in the order a person thinks of
 *  them: open ones first. */
export const SESSION_STATE_FILTERS: SessionState[] = [
  SessionState.SESSION_STATE_RUNNING,
  SessionState.SESSION_STATE_REQUIRES_ACTION,
  SessionState.SESSION_STATE_IDLE,
  SessionState.SESSION_STATE_CLOSED,
]
