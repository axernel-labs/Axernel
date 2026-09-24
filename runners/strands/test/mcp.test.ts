import { execFile } from 'node:child_process'
import { mkdtemp } from 'node:fs/promises'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { promisify } from 'node:util'

import { describe, expect, it } from 'vitest'

import { buildMcpServerConfigs, connectMcp, createMcpClientCloser } from '../src/mcp.js'
import { freshRequest } from './fixtures.js'

const executeFile = promisify(execFile)

describe('MCP configuration', () => {
  it('builds the trusted run-scoped submission process itself', () => {
    const configs = buildMcpServerConfigs(freshRequest, {})
    expect(configs.submission).toEqual({
      command: '/opt/axernel/agent-runtime',
      args: ['submit', 'http://127.0.0.1:8080', 'run-123'],
      env: {},
      transport: 'stdio',
      continueOnError: false,
    })
  })

  it('resolves remote headers and passes only allowed variables to local MCPs', () => {
    const request = {
      ...freshRequest,
      configuration: {
        ...freshRequest.configuration,
        mcpServers: {
          remote: {
            transport: 'sse' as const,
            url: 'https://mcp.example.com',
            headers: { Authorization: 'Bearer ${REMOTE_TOKEN}' },
            continueOnError: true,
          },
          local: {
            transport: 'stdio' as const,
            executable: '/usr/bin/env',
            args: ['--null'],
            workingDirectory: '/workspace',
            environmentVariables: ['LOCAL_TOKEN'],
          },
        },
      },
    }
    const configs = buildMcpServerConfigs(request, {
      REMOTE_TOKEN: 'remote-secret',
      LOCAL_TOKEN: 'local-secret',
      UNRELATED_SECRET: 'must-not-leak',
    })
    expect(configs.remote).toMatchObject({
      url: 'https://mcp.example.com',
      headers: { Authorization: 'Bearer remote-secret' },
      transport: 'sse',
      continueOnError: true,
    })
    expect(configs.local).toMatchObject({
      command: '/usr/bin/env',
      args: ['--null'],
      cwd: '/workspace',
      env: { LOCAL_TOKEN: 'local-secret' },
      transport: 'stdio',
    })
    expect(configs.local?.env).not.toHaveProperty('UNRELATED_SECRET')
  })

  it('fails before spawning when an explicitly selected credential is unavailable', () => {
    const request = {
      ...freshRequest,
      configuration: {
        ...freshRequest.configuration,
        mcpServers: {
          local: {
            transport: 'stdio' as const,
            executable: '/usr/bin/env',
            args: [],
            environmentVariables: ['LOCAL_TOKEN'],
          },
        },
      },
    }
    expect(() => buildMcpServerConfigs(request, {})).toThrow('MCP credential is unavailable')
  })

  it('closes every acquired client once even when one close fails', async () => {
    const calls: string[] = []
    const close = createMcpClientCloser([
      {
        disconnect: () => {
          calls.push('one')
          return Promise.resolve()
        },
      },
      {
        disconnect: () => {
          calls.push('two')
          return Promise.reject(new Error('close failed'))
        },
      },
    ])
    const first = await close()
    const second = await close()
    expect(calls).toEqual(['one', 'two'])
    expect(first).toHaveLength(1)
    expect(second).toBe(first)
  })

  it('discovers the existing Go submission tool with an internally scoped run URL', async () => {
    const root = await mkdtemp(path.join(tmpdir(), 'axernel-mcp-'))
    const binary = path.join(root, 'agent-runtime')
    const poc = path.resolve('../../../../stackdome/stackdome-org/agentexecution')
    await executeFile('go', ['build', '-o', binary, './cmd/agent-runtime'], { cwd: poc })

    const paths: string[] = []
    const server = createServer((request, response) => {
      paths.push(request.url ?? '')
      response.setHeader('content-type', 'application/json')
      response.end(
        JSON.stringify({
          submissions: [],
          maxAttempts: 20,
          outputSchema: freshRequest.configuration.outputSchema,
        }),
      )
    })
    await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
    const address = server.address()
    if (address === null || typeof address === 'string') throw new Error('Test server did not bind')

    try {
      const request = {
        ...freshRequest,
        runId: 'run-scope',
        submission: {
          runtimeExecutable: binary,
          supervisorUrl: `http://127.0.0.1:${address.port}`,
        },
      }
      const managed = await connectMcp(request, {})
      try {
        expect(managed.submissionTool.name).toBe('submission_submit_response')
        expect(JSON.stringify(managed.submissionTool.toolSpec.inputSchema)).not.toContain('runId')
        expect(paths).toEqual(['/internal/v1/runs/run-scope/submissions'])
      } finally {
        await managed.close()
      }
    } finally {
      await new Promise<void>((resolve, reject) =>
        server.close((error) => (error === undefined ? resolve() : reject(error))),
      )
    }
  }, 120_000)
})
