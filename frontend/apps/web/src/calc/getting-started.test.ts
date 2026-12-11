import { expect, it } from 'vitest'
import { gettingStartedSteps, nextStep } from './getting-started'

it('points at the first piece the project is missing', () => {
  const steps = gettingStartedSteps({ configuredModels: 1, environments: 1, agents: 0, sessions: 0 })

  expect(nextStep(steps)?.title).toBe('Define an agent')
})

it('has no next step once a session exists and everything before it does', () => {
  expect(nextStep(gettingStartedSteps({ configuredModels: 1, environments: 1, agents: 1, sessions: 1 }))).toBeNull()
})
