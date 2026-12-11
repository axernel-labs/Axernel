import { describe, expect, it } from 'vitest'
import { RunStatusPhase } from '@/api/contract'
import { failedDuring, formatCountdown, phaseStages, runRailMark, secondsBetween, secondsLeft } from './run-phase'

describe('phaseStages', () => {
  it('lands the marks before the current phase and leaves the ones after it to do', () => {
    expect(phaseStages(RunStatusPhase.Running).map((stage) => stage.status)).toEqual(['done', 'done', 'active', 'todo'])
  })

  it('marks every stage done once the run reached a terminal phase', () => {
    expect(phaseStages(RunStatusPhase.Completed).map((stage) => stage.status)).toEqual(['done', 'done', 'done', 'done'])
  })
})

describe('runRailMark', () => {
  it.each([
    [RunStatusPhase.Completed, { tone: 'ok', shape: 'solid' }],
    [RunStatusPhase.Failed, { tone: 'err', shape: 'ring' }],
    [RunStatusPhase.Cancelled, { tone: 'muted', shape: 'ring' }],
    [RunStatusPhase.Preparing, { tone: 'muted', shape: 'spinner' }],
  ])('marks a %s run', (phase, mark) => {
    expect(runRailMark(phase)).toEqual(mark)
  })
})

describe('failedDuring', () => {
  it.each([
    [{}, RunStatusPhase.Preparing],
    [{ executionStartedAt: '2026-12-01T09:00:00Z' }, RunStatusPhase.Running],
    [{ executionStartedAt: '2026-12-01T09:00:00Z', executionCompletedAt: '2026-12-01T09:01:00Z' }, RunStatusPhase.Publishing],
  ])('reads how far the run got (%o)', (times, phase) => {
    expect(failedDuring({ phase: RunStatusPhase.Failed, ...times })).toBe(phase)
  })
})

describe('secondsBetween', () => {
  it('is null until both ends exist', () => {
    expect(secondsBetween('2026-12-01T09:00:00Z', undefined)).toBeNull()
  })

  it('counts whole seconds', () => {
    expect(secondsBetween('2026-12-01T09:00:00Z', '2026-12-01T09:01:05.400Z')).toBe(65)
  })
})

describe('secondsLeft', () => {
  it('counts down from the start to the time limit and stops at zero', () => {
    const start = '2026-12-01T09:00:00Z'
    expect(secondsLeft(start, 10, Date.parse('2026-12-01T09:09:00Z'))).toBe(60)
    expect(secondsLeft(start, 10, Date.parse('2026-12-01T09:20:00Z'))).toBe(0)
  })
})

describe('formatCountdown', () => {
  it.each([
    [65, '01:05'],
    [3725, '1:02:05'],
  ])('reads %i seconds as %s', (seconds, text) => {
    expect(formatCountdown(seconds)).toBe(text)
  })
})
