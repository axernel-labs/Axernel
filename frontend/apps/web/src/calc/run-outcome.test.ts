import { describe, expect, it } from 'vitest'
import { RunStatusPhase, type components } from '@/api/contract'
import { runOutcome } from './run-outcome'

type RunStatus = components['schemas']['RunStatus']

const status = (overrides: Partial<RunStatus>): RunStatus => ({ phase: RunStatusPhase.Running, ...overrides })

describe('runOutcome', () => {
  it('has no outcome while the run works without a submission', () => {
    expect(runOutcome(status({}))).toBeNull()
  })

  it('shows the result as soon as it is submitted, while the run still publishes', () => {
    expect(runOutcome(status({ phase: RunStatusPhase.Publishing, submission: { result: { value: { answer: 'Canberra' } } } }))).toEqual({
      kind: 'result',
      value: { answer: 'Canberra' },
    })
  })

  it('reads the questions of a run that needs input', () => {
    const questions = [{ id: 'q1', prompt: 'Which year?' }]
    expect(runOutcome(status({ phase: RunStatusPhase.Completed, submission: { needsInput: { questions } } }))).toEqual({ kind: 'needsInput', questions })
  })

  it('reads the reason of a run unable to complete', () => {
    expect(runOutcome(status({ phase: RunStatusPhase.Completed, submission: { unableToComplete: { reason: 'No source' } } }))).toEqual({
      kind: 'unableToComplete',
      reason: 'No source',
    })
  })

  it('leads a failed run with its failure and where it stopped', () => {
    expect(runOutcome(status({ phase: RunStatusPhase.Failed, executionStartedAt: '2026-12-01T09:00:00Z', failure: { code: 'MODEL_FAILED', message: 'Upstream 500' } }))).toEqual({
      kind: 'failed',
      during: RunStatusPhase.Running,
      code: 'MODEL_FAILED',
      message: 'Upstream 500',
    })
  })

  it('says a cancelled run was cancelled', () => {
    expect(runOutcome(status({ phase: RunStatusPhase.Cancelled }))).toEqual({ kind: 'cancelled' })
  })
})
