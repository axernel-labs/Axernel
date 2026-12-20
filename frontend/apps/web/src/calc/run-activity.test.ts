import { describe, expect, it } from 'vitest'
import { RunEventMode, RunEventStatus, RunEventType, SupervisorRunFailureCode, type components } from '@/api/contract'
import { applyRunEvent, initialActivity, type ActivityState } from './run-activity'

type RunEvent = components['schemas']['RunEvent']

let sequence = 0
function event(overrides: Partial<RunEvent>): RunEvent {
  sequence += 1
  return { runId: 'run-1', runAttempt: 1, sequence, timestamp: '2026-12-01T09:00:00Z', type: RunEventType.execution_started, ...overrides }
}

function fold(events: RunEvent[]): ActivityState {
  return events.reduce((state, each) => applyRunEvent(state, each, `c:${each.sequence}`), initialActivity)
}

describe('applyRunEvent', () => {
  it('reads a message and a reasoning step as text in their own voices', () => {
    const state = fold([
      event({ type: RunEventType.assistant_reasoning, text: 'Thinking', truncated: false }),
      event({ type: RunEventType.assistant_message, text: 'Canberra', truncated: false }),
    ])
    expect(state.items.map((item) => (item.kind === 'text' ? [item.voice, item.text] : item.kind))).toEqual([
      ['reasoning', 'Thinking'],
      ['message', 'Canberra'],
    ])
  })

  it('draws no line for a step that said nothing', () => {
    expect(fold([event({ type: RunEventType.assistant_message, text: ' ', truncated: false })]).items).toEqual([])
  })

  it('folds a tool start and its completion into one card that ends in its outcome', () => {
    const state = fold([
      event({ type: RunEventType.tool_started, toolCallId: 't1', toolName: 'write' }),
      event({ type: RunEventType.tool_completed, toolCallId: 't1', toolName: 'write', status: RunEventStatus.failed }),
    ])
    expect(state.items).toEqual([{ kind: 'tool', id: 'tool:t1', callId: 't1', name: 'write', state: 'failed', at: '2026-12-01T09:00:00Z', endedAt: '2026-12-01T09:00:00Z' }])
  })

  it('applying a frame already applied returns the same state', () => {
    const ready = event({ type: RunEventType.session_ready, mode: RunEventMode.fresh })
    const once = applyRunEvent(initialActivity, ready, 'c:1')
    expect(applyRunEvent(once, ready, 'c:1')).toBe(once)
  })

  it('keeps the last frame id as the resume cursor', () => {
    expect(fold([event({}), event({})]).cursor).toBe(`c:${sequence}`)
  })

  it('says a resumed sandbox came back from the checkpoint', () => {
    const [marker] = fold([event({ type: RunEventType.session_ready, mode: RunEventMode.resumed })]).items
    expect(marker).toMatchObject({ kind: 'marker', text: 'Sandbox ready, resumed from the checkpoint' })
  })

  it('names the failure of a failed execution in the danger tone', () => {
    const [marker] = fold([
      event({ type: RunEventType.execution_finished, status: RunEventStatus.failed, error: { code: SupervisorRunFailureCode.MODEL_FAILED, message: 'Upstream 500' } }),
    ]).items
    expect(marker).toMatchObject({ text: 'The agent failed: Upstream 500', tone: 'danger' })
  })
})
