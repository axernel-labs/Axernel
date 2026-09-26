import { describe, expect, expectTypeOf, it } from 'vitest'

import { parseRunRequest, type RunRequest } from '../src/protocol/request.js'
import { freshRequest } from './fixtures.js'

describe('run request', () => {
  it('accepts fresh and resumed requests without accessing storage', () => {
    expect(parseRunRequest(freshRequest).success).toBe(true)
    const resume = { ...freshRequest, sessionDirectory: '/not-created-here', sessionId: 'session-123' }
    expect(parseRunRequest(resume)).toMatchObject({ success: true, data: resume })
  })

  it('requires an explicit unique list of secret environment variable names', () => {
    expect(
      parseRunRequest({ ...freshRequest, secretEnvironmentVariables: ['GH_TOKEN', 'NPM_TOKEN'] }),
    ).toMatchObject({
      success: true,
      data: { secretEnvironmentVariables: ['GH_TOKEN', 'NPM_TOKEN'] },
    })
    const withoutDeclaration = Object.fromEntries(
      Object.entries(freshRequest).filter(([key]) => key !== 'secretEnvironmentVariables'),
    )
    expect(parseRunRequest(withoutDeclaration).success).toBe(false)
    expect(
      parseRunRequest({ ...freshRequest, secretEnvironmentVariables: ['GH_TOKEN', 'GH_TOKEN'] }).success,
    ).toBe(false)
  })

  it('preserves required artifacts and optional artifact absence declarations', () => {
    const request = {
      ...freshRequest,
      artifacts: {
        ...freshRequest.artifacts,
        requirements: [
          ...freshRequest.artifacts.requirements,
          { name: 'extra', fileName: 'extra.txt', required: false },
        ],
      },
    }
    expect(parseRunRequest(request)).toMatchObject({ success: true, data: { artifacts: request.artifacts } })
  })

  it('accepts replies only with a session ID and narrows the inferred input type', () => {
    const input = { reply: { toRunId: 'previous', answers: [{ questionId: 'format', value: 'Markdown' }] } }
    expect(parseRunRequest({ ...freshRequest, input }).success).toBe(false)
    const result = parseRunRequest({ ...freshRequest, sessionId: 'session-123', input })
    expect(result.success).toBe(true)
    if (!result.success || result.data.input.reply === undefined) throw new Error('Expected validated reply')
    expectTypeOf(result.data).toEqualTypeOf<RunRequest>()
    expectTypeOf(result.data.input.reply.toRunId).toEqualTypeOf<string>()
    expectTypeOf(result.data.input.data).toEqualTypeOf<undefined>()
    // @ts-expect-error Requests cannot carry both alternatives, even before runtime validation.
    const both: RunRequest['input'] = { data: {}, reply: input.reply }
    expect(both).toBeDefined()
  })

  it.each([null, '', 'Session/One', '../other', 'a'.repeat(129)])(
    'rejects unsafe session ID %j',
    (sessionId) => {
      expect(parseRunRequest({ ...freshRequest, sessionId }).success).toBe(false)
    },
  )

  it.each([
    {},
    { data: {}, reply: { toRunId: 'previous', answers: [{ questionId: 'q', value: 'a' }] } },
    { data: undefined },
    { data: () => 'not JSON' },
    { data: { number: Infinity } },
    { data: new Date() },
  ])('rejects invalid input %j', (input) => {
    expect(parseRunRequest({ ...freshRequest, input }).success).toBe(false)
  })

  it.each(['totalTokens', 'outputTokens'])('rejects unsupported %s limits', (field) => {
    expect(parseRunRequest({ ...freshRequest, limits: { maxSteps: 50, [field]: 1000 } }).success).toBe(false)
  })

  it.each([0, -1, 1.5])('rejects invalid step count %s', (maxSteps) => {
    expect(parseRunRequest({ ...freshRequest, limits: { maxSteps } }).success).toBe(false)
  })

  it.each([
    { protocolVersion: 1 },
    { workingDirectory: 'relative' },
    { sessionDirectory: '/path\0invalid' },
    { runId: '   ' },
    { executionId: 'unneeded-id' },
    { secretEnvironmentVariables: ['not-an-env-name'] },
    { model: { ...freshRequest.model, apiKeyEnvironmentVariable: 'not-an-env-name' } },
    { model: { ...freshRequest.model, baseUrl: 'file:///tmp/model' } },
    { model: { ...freshRequest.model, baseUrl: 'https://user:secret@gateway.example/v1' } },
    { model: { ...freshRequest.model, baseUrl: 'https://gateway.example/v1?key=secret' } },
  ])('rejects invalid envelope/configuration %j', (patch) => {
    expect(parseRunRequest({ ...freshRequest, ...patch }).success).toBe(false)
  })

  it('accepts each supported MCP transport with credential references', () => {
    const mcpServers = {
      remote: {
        transport: 'streamable-http',
        url: 'https://gateway.example/mcp',
        headers: { 'x-bf-vk': '${BIFROST_MCP_KEY}' },
      },
      events: {
        transport: 'sse',
        url: 'https://tools.example/sse',
        headers: { Authorization: 'Bearer ${MCP_KEY}' },
      },
      local: {
        transport: 'stdio',
        executable: '/opt/tools/server',
        args: ['--read-only'],
        environmentVariables: ['TOOL_KEY'],
      },
    }
    expect(
      parseRunRequest({ ...freshRequest, configuration: { ...freshRequest.configuration, mcpServers } })
        .success,
    ).toBe(true)
  })

  it('accepts explicitly selected skill directories', () => {
    const skills = ['/opt/axernel/skills/review', '/opt/axernel/skills/deploy']
    expect(
      parseRunRequest({ ...freshRequest, configuration: { ...freshRequest.configuration, skills } }),
    ).toMatchObject({ success: true, data: { configuration: { skills } } })
  })

  it.each([
    { skills: ['relative/skill'] },
    { skills: ['/opt/skills/a', '/opt/skills/a'] },
    { skills: ['/opt/skills/../escape'] },
  ])('rejects invalid skill directories %j', ({ skills }) => {
    expect(
      parseRunRequest({ ...freshRequest, configuration: { ...freshRequest.configuration, skills } }).success,
    ).toBe(false)
  })

  it.each([
    { submission: { transport: 'stdio', executable: '/untrusted', args: [], environmentVariables: [] } },
    {
      tool: {
        transport: 'stdio',
        executable: '/tool',
        url: 'https://example.com',
        args: [],
        environmentVariables: [],
      },
    },
    { tool: { transport: 'sse', url: 'https://example.com', headers: { Authorization: 'Bearer secret' } } },
    { tool: { transport: 'sse', url: 'https://example.com', headers: { 'X-Key': 'prefix-${KEY}' } } },
    {
      tool: {
        transport: 'stdio',
        executable: '/tool',
        args: [],
        environmentVariables: [],
        env: { SECRET: 'value' },
      },
    },
  ])('rejects ambiguous/unsafe MCP configuration %j', (mcpServers) => {
    expect(
      parseRunRequest({ ...freshRequest, configuration: { ...freshRequest.configuration, mcpServers } })
        .success,
    ).toBe(false)
  })

  it.each(['../report.txt', '/etc/passwd', 'nested/../../escape', '.'])(
    'rejects escaping artifact filename %s',
    (fileName) => {
      expect(
        parseRunRequest({
          ...freshRequest,
          artifacts: {
            ...freshRequest.artifacts,
            requirements: [{ name: 'report', fileName, required: true }],
          },
        }).success,
      ).toBe(false)
    },
  )

  it('rejects duplicate artifact names or destinations', () => {
    for (const artifact of [
      { name: 'report', fileName: 'other.md', required: true },
      { name: 'other', fileName: 'report.md', required: true },
    ]) {
      expect(
        parseRunRequest({
          ...freshRequest,
          artifacts: {
            ...freshRequest.artifacts,
            requirements: [...freshRequest.artifacts.requirements, artifact],
          },
        }).success,
      ).toBe(false)
    }
  })

  it('bounds the serialized UTF-8 request instead of character count', () => {
    expect(parseRunRequest({ ...freshRequest, input: { data: 'é'.repeat(1_048_576) } }).success).toBe(false)
  })
})
