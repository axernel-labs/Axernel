import { createHarness } from '@strands-agents/harness'
import type { Agent, Tool } from '@strands-agents/sdk'
import { OpenAIModel } from '@strands-agents/sdk/models/openai'

import {
  buildHarnessOptions,
  buildModelOptions,
  scrubCredentialEnvironment,
  type Environment,
} from './agent-config.js'
import { connectMcp, type ManagedMcp } from './mcp.js'
import type { RunRequest } from './protocol/request.js'
import type { PreparedSession } from './session.js'
import { installSubmissionHooks, type SubmissionResult } from './submission.js'

export type ManagedStrandsAgent = {
  readonly agent: Agent
  readonly submissionTool: Tool
  readonly submissionResult: () => SubmissionResult
  readonly close: ManagedMcp['close']
}

type AgentDependencies = {
  readonly environment?: Record<string, string | undefined>
  readonly connect?: (request: RunRequest, environment: Environment) => Promise<ManagedMcp>
}

export async function createStrandsAgent(
  request: RunRequest,
  session: PreparedSession,
  dependencies: AgentDependencies = {},
): Promise<ManagedStrandsAgent> {
  const environment = dependencies.environment ?? process.env
  const model = new OpenAIModel(buildModelOptions(request, environment))
  let mcp: ManagedMcp
  try {
    mcp = await (dependencies.connect ?? connectMcp)(request, environment)
  } finally {
    scrubCredentialEnvironment(request, environment)
  }

  try {
    const agent = await createHarness(buildHarnessOptions(request, model, [...mcp.tools], session))
    const submission = installSubmissionHooks(agent, mcp.submissionTool)
    let closing: ReturnType<ManagedMcp['close']> | undefined
    const close = () => {
      submission.remove()
      closing ??= mcp.close()
      return closing
    }
    return {
      agent,
      submissionTool: mcp.submissionTool,
      submissionResult: submission.result,
      close,
    }
  } catch (error) {
    await mcp.close()
    throw error
  }
}
