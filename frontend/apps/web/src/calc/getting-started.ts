import { ROUTES, type RoutePath } from '@/lib/routes'

export type ProjectCounts = { configuredModels: number; environments: number; agents: number; sessions: number }

export type GettingStartedStep = { title: string; detail: string; to: RoutePath; action: string; done: boolean }

/**
 * The shortest way from an empty project to a first answer, in the order the
 * platform needs the pieces: a model to call, an environment to run in, an
 * agent that joins the two, then a session. A step is done once one exists.
 */
export function gettingStartedSteps(counts: ProjectCounts): GettingStartedStep[] {
  return [
    {
      title: 'Configure a model',
      detail: 'A model provider and the configured model an agent calls.',
      to: ROUTES.modelProviders,
      action: 'Model providers',
      done: counts.configuredModels > 0,
    },
    {
      title: 'Pick an environment',
      detail: 'The sandbox image, resources and tools an agent runs with.',
      to: ROUTES.environments,
      action: 'Environments',
      done: counts.environments > 0,
    },
    {
      title: 'Define an agent',
      detail: 'Instructions, what it takes in and what it must answer with.',
      to: ROUTES.newAgent,
      action: 'New agent',
      done: counts.agents > 0,
    },
    {
      title: 'Start a session',
      detail: 'Send an input, watch the run, read the result.',
      to: ROUTES.newSession,
      action: 'New session',
      done: counts.sessions > 0,
    },
  ]
}

/** The first step still to do, or null once the project has run something. */
export function nextStep(steps: GettingStartedStep[]): GettingStartedStep | null {
  return steps.find((step) => !step.done) ?? null
}
