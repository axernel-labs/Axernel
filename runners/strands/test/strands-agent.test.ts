import { mkdtemp } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'

import { describe, expect, it, vi } from 'vitest'

import { createStrandsAgent } from '../src/strands-agent.js'
import { prepareSession } from '../src/session.js'
import { freshRequest } from './fixtures.js'

describe('Strands agent construction', () => {
  it('scrubs selected credentials and closes MCP when later agent setup fails', async () => {
    const root = await mkdtemp(path.join(tmpdir(), 'axernel-agent-'))
    const request = {
      ...freshRequest,
      sessionDirectory: path.join(root, 'sessions'),
      workingDirectory: root,
      artifacts: { directory: path.join(root, 'artifacts'), requirements: [] },
    }
    const session = await prepareSession(request, { createSessionId: () => 'session-test' })
    const close = vi.fn(() => Promise.resolve([]))
    const environment = { BIFROST_MODEL_KEY: 'model-secret', UNRELATED: 'keep' }

    await expect(
      createStrandsAgent(request, session, {
        environment,
        connect: () =>
          Promise.resolve({
            clients: [],
            tools: [{ name: 'shell' } as never],
            submissionTool: { name: 'submission_submit_response' } as never,
            close,
          }),
      }),
    ).rejects.toThrow()

    expect(environment).toEqual({ UNRELATED: 'keep' })
    expect(close).toHaveBeenCalledOnce()
  })
})
