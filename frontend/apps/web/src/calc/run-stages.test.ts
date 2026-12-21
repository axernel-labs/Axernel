import { expect, it } from 'vitest'
import { RunStatusPhase } from '@/api/contract'
import type { Run } from '@/api/runs'
import { runStages, typicalSeconds } from './run-stages'

const at = (second: number) => new Date(Date.UTC(2026, 11, 1, 9, 0, second)).toISOString()

function run(phase: RunStatusPhase, started?: number, finished?: number, completed?: number): Run {
  const time = (second?: number) => (second === undefined ? undefined : at(second))
  return { createdAt: at(0), status: { phase, executionStartedAt: time(started), executionCompletedAt: time(finished), completedAt: time(completed) } } as Run
}

it.each([
  ['a finished run', run(RunStatusPhase.Completed, 3, 20, 22), [['setup', 3], ['work', 17], ['save', 2]]],
  ['a run still working', run(RunStatusPhase.Running, 3), [['setup', 3], ['work', 37]]],
  ['a run still being set up', run(RunStatusPhase.Preparing), [['setup', 40]]],
  ['a run that failed at work', run(RunStatusPhase.Failed, 3, undefined, 9), [['setup', 3], ['failed', 6]]],
])('splits the time of %s', (_, subject, stages) => {
  expect(runStages(subject, at(40)).map(({ kind, seconds }) => [kind, seconds])).toEqual(stages)
})

it('takes the middle of the completed runs', () => {
  const runs = [run(RunStatusPhase.Completed, 1, 2, 4), run(RunStatusPhase.Completed, 1, 2, 10), run(RunStatusPhase.Completed, 1, 2, 60), run(RunStatusPhase.Failed, 1, 2, 1)]
  expect(typicalSeconds(runs)).toBe(10)
  expect(typicalSeconds([])).toBeNull()
})
