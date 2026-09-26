import { describe, expect, it } from 'vitest'

import {
  buildHarnessOptions,
  buildModelOptions,
  buildUserPrompt,
  credentialEnvironmentVariables,
  scrubCredentialEnvironment,
  secretEnvironmentValues,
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
      skills: [],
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

  it('collects connection and declared tool secrets without removing tool secrets', () => {
    const request = {
      ...freshRequest,
      secretEnvironmentVariables: ['GH_TOKEN', 'NPM_TOKEN'],
    }
    const environment = {
      BIFROST_MODEL_KEY: 'model-secret',
      GH_TOKEN: 'github-secret',
      NPM_TOKEN: 'npm-secret',
    }

    expect(secretEnvironmentValues(request, environment)).toEqual([
      'model-secret',
      'github-secret',
      'npm-secret',
    ])
    scrubCredentialEnvironment(request, environment)
    expect(environment).toEqual({ GH_TOKEN: 'github-secret', NPM_TOKEN: 'npm-secret' })
  })

  it.each([{ GH_TOKEN: undefined }, { GH_TOKEN: '' }])(
    'rejects an unavailable declared tool secret %#',
    ({ GH_TOKEN }) => {
      const request = { ...freshRequest, secretEnvironmentVariables: ['GH_TOKEN'] }
      expect(() => secretEnvironmentValues(request, { BIFROST_MODEL_KEY: 'model-secret', GH_TOKEN })).toThrow(
        'Secret environment variable GH_TOKEN is unavailable',
      )
    },
  )
})
