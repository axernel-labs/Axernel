import {
  AfterToolCallEvent,
  AfterToolsEvent,
  BeforeToolCallEvent,
  type Agent,
  type Tool,
  type ToolResultBlock,
} from '@strands-agents/sdk'
import { z } from 'zod'

const MAX_SUBMISSION_ATTEMPTS = 20

const feedbackSchema = z
  .object({
    accepted: z.boolean(),
    attempt: z.number().int().min(1).max(MAX_SUBMISSION_ATTEMPTS),
    maxAttempts: z.literal(MAX_SUBMISSION_ATTEMPTS),
    attemptsRemaining: z
      .number()
      .int()
      .min(0)
      .max(MAX_SUBMISSION_ATTEMPTS - 1),
    errors: z.array(z.string()).optional(),
    guidance: z.string(),
  })
  .superRefine((feedback, context) => {
    if (feedback.attemptsRemaining !== feedback.maxAttempts - feedback.attempt)
      context.addIssue({ code: 'custom', message: 'Submission attempt accounting is inconsistent' })
    if (feedback.accepted && (feedback.errors?.length ?? 0) > 0)
      context.addIssue({ code: 'custom', message: 'Accepted submission feedback contains errors' })
  })
  .readonly()

const outcomeSchema = z
  .object({ kind: z.enum(['result', 'needs_input', 'unable_to_complete']) })
  .passthrough()

export type SubmissionFeedback = z.output<typeof feedbackSchema>
export type SubmissionOutcome = z.output<typeof outcomeSchema>['kind']

export type SubmissionResult =
  | { readonly status: 'missing' }
  | {
      readonly status: 'rejected'
      readonly attempt: number
      readonly attemptsRemaining: number
    }
  | { readonly status: 'accepted'; readonly outcome: SubmissionOutcome; readonly attempt: number }
  | { readonly status: 'unavailable' }

export function parseSubmissionFeedback(text: string, toolStatus: 'success' | 'error'): SubmissionFeedback {
  let decoded: unknown
  try {
    decoded = JSON.parse(text) as unknown
  } catch (error) {
    throw new Error('Submission feedback is invalid JSON', { cause: error })
  }
  const parsed = feedbackSchema.safeParse(decoded)
  if (!parsed.success) throw new Error('Submission feedback is invalid', { cause: parsed.error })
  if ((parsed.data.accepted && toolStatus !== 'success') || (!parsed.data.accepted && toolStatus !== 'error'))
    throw new Error('Submission feedback status disagrees with the MCP tool status')
  return parsed.data
}

function feedbackText(result: ToolResultBlock): string {
  if (result.content.length !== 1 || result.content[0]?.type !== 'textBlock')
    throw new Error('Submission feedback must contain one text block')
  return result.content[0].text
}

export function installSubmissionHooks(agent: Agent, submissionTool: Tool) {
  let state: SubmissionResult = { status: 'missing' }

  const removeBefore = agent.addHook(BeforeToolCallEvent, (event) => {
    if (state.status === 'accepted' || state.status === 'unavailable')
      event.cancel = 'The submission is final; no more tools may run.'
    if (state.status === 'rejected' && state.attemptsRemaining === 0)
      event.cancel = 'Submission attempts are exhausted; no more tools may run.'
  })

  const removeAfter = agent.addHook(AfterToolCallEvent, (event) => {
    if (event.tool !== submissionTool) return
    if (
      state.status === 'accepted' ||
      state.status === 'unavailable' ||
      (state.status === 'rejected' && state.attemptsRemaining === 0)
    )
      return
    try {
      const feedback = parseSubmissionFeedback(feedbackText(event.result), event.result.status)
      if (!feedback.accepted) {
        state = {
          status: 'rejected',
          attempt: feedback.attempt,
          attemptsRemaining: feedback.attemptsRemaining,
        }
        return
      }
      const outcome = outcomeSchema.parse(event.toolUse.input).kind
      state = { status: 'accepted', outcome, attempt: feedback.attempt }
    } catch {
      state = { status: 'unavailable' }
    }
  })

  const removeAfterTools = agent.addHook(AfterToolsEvent, (event) => {
    if (
      state.status === 'accepted' ||
      state.status === 'unavailable' ||
      (state.status === 'rejected' && state.attemptsRemaining === 0)
    )
      event.endTurn = true
  })

  return {
    result: (): SubmissionResult => state,
    remove: () => {
      removeAfterTools()
      removeAfter()
      removeBefore()
    },
  }
}
