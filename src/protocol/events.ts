import { z } from 'zod'

import {
  boundedText,
  countSchema,
  identifierSchema,
  jsonValueSchema,
  MAX_DETAIL_BYTES,
  MAX_EVENT_BYTES,
  positiveCountSchema,
  PROTOCOL_VERSION,
  reasonSchema,
  sessionIdSchema,
} from './values.js'

const outcomeSchema = z.enum(['result', 'needs_input'])
const submissionReceiptSchema = z
  .strictObject({ attempt: positiveCountSchema, outcome: outcomeSchema })
  .readonly()
const detailSchema = z
  .discriminatedUnion('status', [
    z.strictObject({
      status: z.literal('complete'),
      value: jsonValueSchema.refine(
        (value) => Buffer.byteLength(JSON.stringify(value), 'utf8') <= MAX_DETAIL_BYTES,
        { message: 'Detail exceeds serialized byte limit' },
      ),
    }),
    z
      .strictObject({
        status: z.literal('truncated'),
        preview: boundedText(MAX_DETAIL_BYTES),
        originalBytes: positiveCountSchema,
      })
      .refine((detail) => detail.originalBytes > Buffer.byteLength(detail.preview, 'utf8'), {
        message: 'Truncated detail must be shorter than its original content',
      }),
    z.strictObject({ status: z.literal('omitted'), reason: reasonSchema }),
  ])
  .readonly()

const countFields = { inputTokens: countSchema, outputTokens: countSchema, totalTokens: countSchema }
const usageSchema = z
  .discriminatedUnion('status', [
    z.strictObject({ status: z.literal('unavailable'), reason: reasonSchema }),
    z
      .strictObject({ status: z.literal('observed'), ...countFields })
      .refine((usage) => usage.totalTokens === usage.inputTokens + usage.outputTokens, {
        message: 'Total tokens must equal input plus output tokens',
      }),
    z
      .strictObject({
        status: z.literal('partial'),
        reason: reasonSchema,
        inputTokens: countSchema.optional(),
        outputTokens: countSchema.optional(),
        totalTokens: countSchema.optional(),
      })
      .refine(
        (usage) =>
          usage.inputTokens !== undefined ||
          usage.outputTokens !== undefined ||
          usage.totalTokens !== undefined,
        {
          message: 'Partial usage requires at least one observed count',
        },
      ),
  ])
  .readonly()

const historySchema = z
  .discriminatedUnion('status', [
    z.strictObject({ status: z.literal('complete') }),
    z.strictObject({
      status: z.literal('incomplete'),
      reasons: z.array(reasonSchema).min(1).max(32).readonly(),
    }),
  ])
  .readonly()
const unavailableSessionSchema = z
  .strictObject({ status: z.literal('unavailable'), reason: reasonSchema })
  .readonly()
const readySessionSchema = z.strictObject({ status: z.literal('ready') }).readonly()
const errorSchema = z
  .strictObject({
    code: z.enum([
      'INVALID_REQUEST',
      'SESSION_NOT_FOUND',
      'SESSION_INCOMPATIBLE',
      'SESSION_CORRUPT',
      'SESSION_INCOMPLETE',
      'INITIALIZATION_FAILED',
      'MODEL_FAILED',
      'STEP_LIMIT_REACHED',
      'SUBMISSION_MISSING',
      'SUBMISSION_REJECTED',
      'SUBMISSION_UNAVAILABLE',
      'SESSION_SAVE_FAILED',
      'OUTPUT_FAILED',
      'INTERNAL_ERROR',
    ]),
    message: reasonSchema,
  })
  .readonly()

const finishedFields = {
  durationMs: countSchema,
  steps: countSchema.nullable(),
  nativeStopReason: reasonSchema.optional(),
  usage: usageSchema,
  history: historySchema,
  cleanupErrors: z.array(reasonSchema).max(32).readonly(),
}
const completedExecutionSchema = z.strictObject({
  ...finishedFields,
  status: z.literal('completed'),
  sessionId: sessionIdSchema,
  submission: submissionReceiptSchema,
  sessionState: readySessionSchema,
})
const failedExecutionSchema = z.strictObject({
  ...finishedFields,
  status: z.literal('failed'),
  sessionId: sessionIdSchema.nullable(),
  submission: submissionReceiptSchema.optional(),
  sessionState: unavailableSessionSchema,
  error: errorSchema,
})
const cancelledExecutionSchema = z.strictObject({
  ...finishedFields,
  status: z.literal('cancelled'),
  sessionId: sessionIdSchema.nullable(),
  submission: submissionReceiptSchema.optional(),
  sessionState: unavailableSessionSchema,
  reason: reasonSchema,
})
const reviewFields = {
  attempt: positiveCountSchema,
  maxAttempts: positiveCountSchema,
  attemptsRemaining: countSchema,
}
const acceptedSubmissionSchema = z.strictObject({
  type: z.literal('submission.reviewed'),
  accepted: z.literal(true),
  ...reviewFields,
  outcome: outcomeSchema,
})
const rejectedSubmissionSchema = z.strictObject({
  type: z.literal('submission.reviewed'),
  accepted: z.literal(false),
  ...reviewFields,
  errors: z.array(reasonSchema).min(1).max(128).readonly(),
})

function hasConsistentAttempts(
  review: z.output<typeof acceptedSubmissionSchema> | z.output<typeof rejectedSubmissionSchema>,
): boolean {
  return (
    review.attempt <= review.maxAttempts && review.attemptsRemaining === review.maxAttempts - review.attempt
  )
}

const sessionReadySchema = z.strictObject({
  type: z.literal('session.ready'),
  sessionId: sessionIdSchema,
  mode: z.enum(['fresh', 'resumed']),
})
const executionStartedSchema = z.strictObject({
  type: z.literal('execution.started'),
  sessionId: sessionIdSchema,
})
const assistantMessageSchema = z.strictObject({
  type: z.literal('assistant.message'),
  messageId: identifierSchema,
  blocks: z
    .array(
      z
        .strictObject({
          type: z.literal('text'),
          text: boundedText(MAX_DETAIL_BYTES),
          truncated: z.boolean(),
        })
        .readonly(),
    )
    .min(1)
    .max(64)
    .readonly(),
})
const toolStartedSchema = z.strictObject({
  type: z.literal('tool.started'),
  toolCallId: identifierSchema,
  toolName: identifierSchema,
  arguments: detailSchema,
})
const toolCompletedSchema = z.strictObject({
  type: z.literal('tool.completed'),
  toolCallId: identifierSchema,
  toolName: identifierSchema,
  status: z.enum(['succeeded', 'failed']),
  result: detailSchema,
})

const envelope = {
  protocolVersion: z.literal(PROTOCOL_VERSION),
  runId: identifierSchema,
  sequence: positiveCountSchema,
  timestamp: z.iso.datetime(),
}

// Compose the envelope into each strict object instead of stripping unknown fields.
const submissionReviewedEventSchema = z
  .discriminatedUnion('accepted', [
    acceptedSubmissionSchema.extend(envelope),
    rejectedSubmissionSchema.extend(envelope),
  ])
  .refine(hasConsistentAttempts, { message: 'Submission attempt counts are inconsistent' })

const executionFinishedEventSchema = z.discriminatedUnion('status', [
  completedExecutionSchema.extend({ ...envelope, type: z.literal('execution.finished') }),
  failedExecutionSchema
    .extend({ ...envelope, runId: identifierSchema.nullable(), type: z.literal('execution.finished') })
    .refine((event) => event.runId !== null || event.error.code === 'INVALID_REQUEST', {
      message: 'Only pre-validation errors may omit run correlation',
    }),
  cancelledExecutionSchema
    .extend({ ...envelope, runId: identifierSchema.nullable(), type: z.literal('execution.finished') })
    .refine((event) => event.runId !== null || (event.sessionId === null && event.submission === undefined), {
      message: 'Cancellation without run correlation must precede session execution',
    }),
])
export const runnerEventSchema = z
  .discriminatedUnion('type', [
    sessionReadySchema.extend(envelope),
    executionStartedSchema.extend(envelope),
    assistantMessageSchema.extend(envelope),
    toolStartedSchema.extend(envelope),
    toolCompletedSchema.extend(envelope),
    submissionReviewedEventSchema,
    executionFinishedEventSchema,
  ])
  .refine((event) => Buffer.byteLength(JSON.stringify(event), 'utf8') <= MAX_EVENT_BYTES, {
    message: `Event exceeds ${MAX_EVENT_BYTES} serialized UTF-8 bytes`,
  })
  .readonly()

export type RunnerEvent = z.output<typeof runnerEventSchema>
export type ExecutionFinishedEvent = Extract<RunnerEvent, { readonly type: 'execution.finished' }>

export function parseRunnerEvent(value: unknown) {
  return runnerEventSchema.safeParse(value)
}
