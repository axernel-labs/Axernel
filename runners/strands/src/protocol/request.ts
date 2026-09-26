import path from 'node:path'

import { z } from 'zod'

import {
  countSchema,
  identifierSchema,
  jsonValueSchema,
  MAX_REQUEST_BYTES,
  nonBlankText,
  positiveCountSchema,
  PROTOCOL_VERSION,
  sessionIdSchema,
} from './values.js'

const absolutePathSchema = nonBlankText.refine((value) => path.isAbsolute(value) && !value.includes('\0'), {
  message: 'Must be an absolute path without null bytes',
})
const skillDirectorySchema = absolutePathSchema.refine(
  (value) => value.split(path.sep).every((part) => part !== '.' && part !== '..'),
  { message: 'Skill directory must not contain dot or parent segments' },
)
const skillsSchema = z
  .array(skillDirectorySchema)
  .max(64)
  .refine(
    (directories) =>
      new Set(directories.map((directory) => path.resolve(directory))).size === directories.length,
    {
      message: 'Skill directories must be unique',
    },
  )
  .readonly()
const artifactFileNameSchema = nonBlankText.refine(
  (value) =>
    !value.includes('\0') &&
    !value.includes('\\') &&
    value.split('/').every((part) => part !== '' && part !== '.' && part !== '..'),
  { message: 'Must be a relative file path without empty, dot or parent segments' },
)
const environmentVariableSchema = z.string().regex(/^[A-Za-z_][A-Za-z0-9_]*$/u)
const secretEnvironmentVariablesSchema = z
  .array(environmentVariableSchema)
  .max(128)
  .refine((variables) => new Set(variables).size === variables.length, {
    message: 'Secret environment variable names must be unique',
  })
  .readonly()
const endpointSchema = z.url().refine(
  (value) => {
    const url = new URL(value)
    return (
      ['http:', 'https:'].includes(url.protocol) &&
      url.username === '' &&
      url.password === '' &&
      url.search === '' &&
      url.hash === ''
    )
  },
  { message: 'Must be an HTTP(S) URL without credentials, query parameters or fragments' },
)

const headersSchema = z
  .record(nonBlankText, nonBlankText)
  .superRefine((headers, context) => {
    for (const [name, value] of Object.entries(headers)) {
      const pattern =
        name.toLowerCase() === 'authorization'
          ? /^Bearer \$\{(?:env:)?[A-Za-z_][A-Za-z0-9_]*\}$/u
          : /^\$\{(?:env:)?[A-Za-z_][A-Za-z0-9_]*\}$/u
      if (!pattern.test(value))
        context.addIssue({
          code: 'custom',
          path: [name],
          message: 'Header must reference one credential environment variable',
        })
    }
  })
  .readonly()

const remoteMcpFields = {
  url: endpointSchema,
  headers: headersSchema.optional(),
  continueOnError: z.boolean().optional(),
}
const mcpServerSchema = z
  .discriminatedUnion('transport', [
    z.strictObject({ transport: z.literal('streamable-http'), ...remoteMcpFields }),
    z.strictObject({ transport: z.literal('sse'), ...remoteMcpFields }),
    z.strictObject({
      transport: z.literal('stdio'),
      executable: absolutePathSchema,
      args: z.array(z.string().max(4096)).max(128).readonly(),
      workingDirectory: absolutePathSchema.optional(),
      environmentVariables: z.array(environmentVariableSchema).max(128).readonly(),
      continueOnError: z.boolean().optional(),
    }),
  ])
  .readonly()

const mcpNameSchema = z
  .string()
  .min(1)
  .max(128)
  .regex(/^[a-zA-Z0-9_-]+$/u)
  .refine((name) => name !== 'submission', { message: 'The submission MCP namespace is reserved' })
const attachmentSchema = z
  .strictObject({
    name: nonBlankText,
    path: absolutePathSchema,
    description: nonBlankText.optional(),
    mediaType: nonBlankText,
    sizeBytes: countSchema,
    sha256: z.string().regex(/^[a-f0-9]{64}$/u),
  })
  .readonly()
const attachmentFields = {
  sessionAttachments: z.array(attachmentSchema).max(128).readonly().optional(),
  runAttachments: z.array(attachmentSchema).max(128).readonly().optional(),
}
const replySchema = z
  .strictObject({
    toRunId: identifierSchema,
    answers: z
      .array(z.strictObject({ questionId: identifierSchema, value: nonBlankText }).readonly())
      .min(1)
      .max(128)
      .readonly(),
  })
  .readonly()

// The absent alternative is also excluded from the inferred TypeScript type.
const inputSchema = z
  .union([
    z.strictObject({ data: jsonValueSchema, reply: z.never().optional(), ...attachmentFields }),
    z.strictObject({ reply: replySchema, data: z.never().optional(), ...attachmentFields }),
  ])
  .readonly()

const artifactRequirementSchema = z
  .strictObject({
    name: identifierSchema,
    fileName: artifactFileNameSchema,
    mediaType: nonBlankText.optional(),
    required: z.boolean(),
  })
  .readonly()
const artifactRequirementsSchema = z
  .array(artifactRequirementSchema)
  .max(128)
  .superRefine((requirements, context) => {
    const names = new Set<string>()
    const paths = new Set<string>()
    for (const [index, requirement] of requirements.entries()) {
      if (names.has(requirement.name) || paths.has(requirement.fileName)) {
        context.addIssue({
          code: 'custom',
          path: [index],
          message: 'Artifact names and destinations must be unique',
        })
      }
      names.add(requirement.name)
      paths.add(requirement.fileName)
    }
  })
  .readonly()

export const runRequestSchema = z
  .strictObject({
    protocolVersion: z.literal(PROTOCOL_VERSION),
    runId: identifierSchema,
    sessionDirectory: absolutePathSchema,
    sessionId: sessionIdSchema.optional(),
    workingDirectory: absolutePathSchema,
    secretEnvironmentVariables: secretEnvironmentVariablesSchema,
    configuration: z
      .strictObject({
        instructions: z
          .string()
          .min(1)
          .refine((value) => value.trim().length > 0),
        outputSchema: z.record(z.string(), jsonValueSchema).readonly(),
        skills: skillsSchema.optional(),
        mcpServers: z
          .record(mcpNameSchema, mcpServerSchema)
          .refine((servers) => Object.keys(servers).length <= 64)
          .readonly(),
      })
      .readonly(),
    submission: z
      .strictObject({ runtimeExecutable: absolutePathSchema, supervisorUrl: endpointSchema })
      .readonly(),
    artifacts: z
      .strictObject({ directory: absolutePathSchema, requirements: artifactRequirementsSchema })
      .readonly(),
    input: inputSchema,
    model: z
      .strictObject({
        baseUrl: endpointSchema,
        modelId: nonBlankText,
        apiKeyEnvironmentVariable: environmentVariableSchema,
        maxOutputTokens: positiveCountSchema.optional(),
      })
      .readonly(),
    limits: z.strictObject({ maxSteps: positiveCountSchema }).readonly(),
  })
  .superRefine((request, context) => {
    if (request.input.reply !== undefined && request.sessionId === undefined) {
      context.addIssue({
        code: 'custom',
        path: ['sessionId'],
        message: 'A reply requires an existing session ID',
      })
    }
    if (Buffer.byteLength(JSON.stringify(request), 'utf8') > MAX_REQUEST_BYTES) {
      context.addIssue({
        code: 'custom',
        message: `Request exceeds ${MAX_REQUEST_BYTES} serialized UTF-8 bytes`,
      })
    }
  })
  .readonly()

export type RunRequest = z.output<typeof runRequestSchema>

export function parseRunRequest(value: unknown) {
  return runRequestSchema.safeParse(value)
}
