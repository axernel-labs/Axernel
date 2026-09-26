import type { HarnessAgentOptions } from '@strands-agents/harness'
import type { Model, ToolList } from '@strands-agents/sdk'
import type { OpenAIModelOptions } from '@strands-agents/sdk/models/openai'
import { ContextInjector } from '@strands-agents/sdk/vended-plugins/context-injector'
import { ContextOffloader } from '@strands-agents/sdk/vended-plugins/context-offloader'

import type { RunRequest } from './protocol/request.js'
import type { PreparedSession } from './session.js'

export type Environment = Readonly<Record<string, string | undefined>>

const environmentReference = /\$\{(?:env:)?([A-Za-z_][A-Za-z0-9_]*)\}/gu
const outcomeInstructions = [
  "Work toward the user's requested deliverable using the available context and tools. Resolve uncertainty yourself when you can.",
  'Before searching, identify the inputs needed for the requested deliverable and a concrete source for each: the request, supplied material, the working directory, or a task-relevant tool. Follow other leads only when the request or evidence points to them.',
  'If an essential caller-owned input has no concrete source, submit needs_input with the exact question. Searching filesystem roots, runner or session files, logs, and unrelated locations is not a way to discover unspecified caller input.',
  'Before submitting, judge completion against the entire requested deliverable, not the usefulness of intermediate findings. If the task asks you to inspect, change, build, or evaluate a target, explaining why that target is unavailable does not complete that work.',
  '- result: You produced the requested deliverable or fully answered the requested question. A negative finding counts only when establishing that fact itself fulfills the request.',
  '- needs_input: Essential information or a decision is missing, only the requester can supply it, and receiving it would let you continue. Submit precise questions when no task-relevant lead remains.',
  '- unable_to_complete: A required target, evidence, or capability is unavailable after reasonable task-relevant investigation, so you cannot produce the requested deliverable as specified. State the blocker and useful work completed; do not submit a result that merely describes why the work could not be done.',
  'Report only work and checks you actually performed.',
].join('\n')

function requiredEnvironmentValue(
  environment: Environment,
  variable: string,
  purpose: 'model' | 'MCP',
): string {
  const value = environment[variable]
  if (value === undefined || value.length === 0) throw new Error(`${purpose} credential is unavailable`)
  return value
}

export function interpolateCredential(value: string, environment: Environment): string {
  return value.replace(environmentReference, (_reference, variable: string) =>
    requiredEnvironmentValue(environment, variable, 'MCP'),
  )
}

export function buildModelOptions(request: RunRequest, environment: Environment): OpenAIModelOptions {
  const apiKey = requiredEnvironmentValue(environment, request.model.apiKeyEnvironmentVariable, 'model')
  return {
    api: 'chat',
    apiKey,
    modelId: request.model.modelId,
    clientConfig: { baseURL: request.model.baseUrl },
    ...(request.model.maxOutputTokens === undefined ? {} : { maxTokens: request.model.maxOutputTokens }),
  }
}

export function credentialEnvironmentVariables(request: RunRequest): Set<string> {
  const variables = new Set<string>([request.model.apiKeyEnvironmentVariable])
  for (const server of Object.values(request.configuration.mcpServers)) {
    if (server.transport === 'stdio') {
      for (const variable of server.environmentVariables) variables.add(variable)
      continue
    }
    for (const value of Object.values(server.headers ?? {})) {
      for (const match of value.matchAll(environmentReference)) {
        const variable = match[1]
        if (variable !== undefined) variables.add(variable)
      }
    }
  }
  return variables
}

export function secretEnvironmentValues(request: RunRequest, environment: Environment): readonly string[] {
  const connectionValues = [...credentialEnvironmentVariables(request)]
    .map((variable) => environment[variable])
    .filter((value): value is string => value !== undefined && value.length > 0)
  const toolValues = request.secretEnvironmentVariables.map((variable) => {
    const value = environment[variable]
    if (value === undefined || value.length === 0)
      throw new Error(`Secret environment variable ${variable} is unavailable`)
    return value
  })
  return [...new Set([...connectionValues, ...toolValues])]
}

export function scrubCredentialEnvironment(
  request: RunRequest,
  environment: Record<string, string | undefined>,
): void {
  for (const variable of credentialEnvironmentVariables(request)) delete environment[variable]
}

export function buildHarnessOptions(
  request: RunRequest,
  model: Model,
  tools: ToolList,
  session: Pick<PreparedSession, 'sessionManager' | 'storage' | 'agentId' | 'skills'>,
): HarnessAgentOptions {
  return {
    model,
    effort: 'auto',
    instructions: `${request.configuration.instructions}\n\n${outcomeInstructions}`,
    tools,
    builtinTools: ['shell', 'read', 'write', 'edit'],
    builtinPlugins: ['todos', 'environment'],
    backgroundTasks: false,
    memory: false,
    skills: session.skills.length > 0 ? [...session.skills] : false,
    contextManager: 'auto',
    plugins: [
      new ContextInjector({
        name: 'axernel:step-budget',
        trigger: 'everyTurn',
        renderContent: ({ agent }) => {
          const used = agent.metrics.latestAgentInvocation?.cycles.length
          if (used === undefined) return Promise.resolve(undefined)
          const remaining = request.limits.maxSteps - used + 1
          if (remaining < 1 || remaining > 3) return Promise.resolve(undefined)
          return Promise.resolve(
            `Only ${remaining} turn${remaining === 1 ? ' remains' : 's remain'} before the step limit. Stop exploratory searches and submit the best honest outcome through submission_submit_response now: result if the requested work is complete, needs_input if caller information would unblock it, or unable_to_complete if the requested work cannot be completed.`,
          )
        },
      }),
      new ContextOffloader({
        storage: session.storage,
        evictAfterCycles: null,
      }),
    ],
    session: false,
    sessionManager: session.sessionManager,
    storage: session.storage,
    id: session.agentId,
    printer: false,
    toolExecutor: 'sequential',
  }
}

export function buildUserPrompt(request: RunRequest): string {
  const requirements = request.artifacts.requirements.map((requirement) => ({
    name: requirement.name,
    fileName: requirement.fileName,
    required: requirement.required,
    ...(requirement.mediaType === undefined ? {} : { mediaType: requirement.mediaType }),
  }))
  return [
    'Complete the Axernel task below.',
    `Write declared artifacts inside ${request.artifacts.directory}.`,
    'The supervisor validates submitted results and artifacts. A rejected submission is feedback: repair the result or artifacts and call submission_submit_response again in this same turn.',
    'Submit exactly one outcome through submission_submit_response: result, needs_input, or unable_to_complete. Only an accepted response from that tool completes the run.',
    'After acceptance, stop. Do not call more tools.',
    '',
    JSON.stringify({ input: request.input, artifactRequirements: requirements }, null, 2),
  ].join('\n')
}
