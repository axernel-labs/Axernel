import { describe, expect, it } from 'vitest'

import {
  buildHarnessOptions,
  buildModelOptions,
  buildUserPrompt,
  credentialEnvironmentVariables,
} from '../src/agent-config.js'
import { freshRequest } from './fixtures.js'

describe('agent configuration', () => {
  it('maps the selected OpenAI-compatible model without aggregate token limits', () => {
    expect(buildModelOptions(freshRequest, { BIFROST_MODEL_KEY: 'secret' })).toEqual({
      api: 'chat',
      apiKey: 'secret',
      modelId: 'provider/model',
      clientConfig: { baseURL: 'https://gateway.example/v1' },
      maxTokens: 4096,
    })
  })

  it('fails when the selected model credential is absent', () => {
    expect(() => buildModelOptions(freshRequest, {})).toThrow('model credential is unavailable')
  })

  it('pins the small approved harness feature set and the prepared native session', () => {
    const model = { name: 'model' }
    const clients = [{ name: 'submission' }]
    const sessionManager = { name: 'sessions' }
    const storage = { name: 'storage' }
    const session = {
      agentId: 'axernel-agent' as const,
      sessionManager,
      storage,
    }
    const options = buildHarnessOptions(freshRequest, model as never, clients as never, session as never)

    expect(options).toMatchObject({
      model,
      tools: clients,
      builtinTools: ['shell', 'read', 'write', 'edit'],
      builtinPlugins: ['todos', 'environment'],
      backgroundTasks: false,
      memory: false,
      skills: false,
      contextManager: 'auto',
      session: false,
      printer: false,
      toolExecutor: 'sequential',
      id: 'axernel-agent',
      sessionManager,
      storage,
    })
    expect(options).not.toHaveProperty('structuredOutputSchema')
  })

  it('tells the agent where artifacts go and that only the trusted tool completes the run', () => {
    const prompt = buildUserPrompt(freshRequest)
    expect(prompt).toContain('/workspace/artifacts/run-123')
    expect(prompt).toContain('report.md')
    expect(prompt).toContain('submission_submit_response')
    expect(prompt).toContain('unable_to_complete')
  })

  it('finds only explicitly referenced credential variables', () => {
    const request = {
      ...freshRequest,
      configuration: {
        ...freshRequest.configuration,
        mcpServers: {
          remote: {
            transport: 'streamable-http' as const,
            url: 'https://mcp.example.com',
            headers: { Authorization: 'Bearer ${REMOTE_TOKEN}' },
          },
          local: {
            transport: 'stdio' as const,
            executable: '/usr/bin/env',
            args: [],
            environmentVariables: ['LOCAL_TOKEN'],
          },
        },
      },
    }
    expect(credentialEnvironmentVariables(request)).toEqual(
      new Set(['BIFROST_MODEL_KEY', 'REMOTE_TOKEN', 'LOCAL_TOKEN']),
    )
  })
})
