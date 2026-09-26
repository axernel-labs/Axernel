import { cp, mkdir, mkdtemp, readFile, rm, symlink, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'

import {
  Agent,
  Model,
  tool,
  type BaseModelConfig,
  type Message,
  type ModelStreamEvent,
} from '@strands-agents/sdk'
import { createHarness } from '@strands-agents/harness'
import { ContextOffloader } from '@strands-agents/sdk/vended-plugins/context-offloader'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { z } from 'zod'

import { parseRunRequest, type RunRequest } from '../src/protocol/request.js'
import { buildHarnessOptions } from '../src/agent-config.js'
import { completeSession, prepareSession, type PreparedSession } from '../src/session.js'
import { freshRequest } from './fixtures.js'

const temporaryDirectories: string[] = []

async function temporaryDirectory(): Promise<string> {
  const directory = await mkdtemp(path.join(tmpdir(), 'axernel-session-test-'))
  temporaryDirectories.push(directory)
  return directory
}

afterEach(async () => {
  await Promise.all(
    temporaryDirectories.splice(0).map((directory) => rm(directory, { recursive: true, force: true })),
  )
})

function request(overrides: Partial<RunRequest>): RunRequest {
  const parsed = parseRunRequest({ ...freshRequest, ...overrides })
  if (!parsed.success) throw parsed.error
  return parsed.data
}

class TextModel extends Model<BaseModelConfig> {
  private config: BaseModelConfig = { modelId: 'session-test-model' }
  readonly observedMessages: string[] = []

  updateConfig(config: BaseModelConfig): void {
    this.config = { ...this.config, ...config }
  }

  getConfig(): BaseModelConfig {
    return this.config
  }

  async *stream(messages: Message[]): AsyncGenerator<ModelStreamEvent> {
    await Promise.resolve()
    this.observedMessages.push(JSON.stringify(messages))
    yield { type: 'modelMessageStartEvent', role: 'assistant' }
    yield { type: 'modelContentBlockStartEvent' }
    yield { type: 'modelContentBlockDeltaEvent', delta: { type: 'textDelta', text: 'Acknowledged.' } }
    yield { type: 'modelContentBlockStopEvent' }
    yield { type: 'modelMessageStopEvent', stopReason: 'endTurn' }
    yield { type: 'modelMetadataEvent', usage: { inputTokens: 1, outputTokens: 1, totalTokens: 2 } }
  }
}

function createAgent(session: PreparedSession, model: Model): Agent {
  return new Agent({
    id: session.agentId,
    model,
    sessionManager: session.sessionManager,
    storage: session.storage,
    contextManager: false,
    printer: false,
    retryStrategy: null,
  })
}

type ScriptedReply =
  | { readonly kind: 'text'; readonly text: string }
  | {
      readonly kind: 'tool'
      readonly name: string
      readonly toolUseId: string
      readonly input: Readonly<Record<string, string>>
    }

class ScriptedModel extends Model<BaseModelConfig> {
  private config: BaseModelConfig = { modelId: 'scripted-session-test-model' }
  private call = 0

  constructor(private readonly reply: (call: number, messages: string) => ScriptedReply) {
    super()
  }

  updateConfig(config: BaseModelConfig): void {
    this.config = { ...this.config, ...config }
  }

  getConfig(): BaseModelConfig {
    return this.config
  }

  async *stream(messages: Message[]): AsyncGenerator<ModelStreamEvent> {
    await Promise.resolve()
    this.call += 1
    const reply = this.reply(this.call, JSON.stringify(messages))
    yield { type: 'modelMessageStartEvent', role: 'assistant' }
    yield {
      type: 'modelContentBlockStartEvent',
      ...(reply.kind === 'tool'
        ? { start: { type: 'toolUseStart', name: reply.name, toolUseId: reply.toolUseId } }
        : {}),
    }
    yield {
      type: 'modelContentBlockDeltaEvent',
      delta:
        reply.kind === 'tool'
          ? { type: 'toolUseInputDelta', input: JSON.stringify(reply.input) }
          : { type: 'textDelta', text: reply.text },
    }
    yield { type: 'modelContentBlockStopEvent' }
    yield { type: 'modelMessageStopEvent', stopReason: reply.kind === 'tool' ? 'toolUse' : 'endTurn' }
    yield { type: 'modelMetadataEvent', usage: { inputTokens: 1, outputTokens: 1, totalTokens: 2 } }
  }
}

function createOffloadingAgent(session: PreparedSession, model: Model, largeResult: string): Agent {
  return new Agent({
    id: session.agentId,
    model,
    sessionManager: session.sessionManager,
    storage: session.storage,
    plugins: [
      new ContextOffloader({
        storage: session.storage,
        maxResultTokens: 10,
        previewTokens: 2,
        evictAfterCycles: null,
      }),
    ],
    tools: [
      tool({
        name: 'large_result',
        description: 'Returns a deterministic large result.',
        inputSchema: z.strictObject({}),
        callback: () => largeResult,
      }),
    ],
    contextManager: false,
    toolExecutor: 'sequential',
    printer: false,
    retryStrategy: null,
  })
}

describe('prepareSession', () => {
  it('creates a fresh session ID without overwriting an existing session', async () => {
    const sessionDirectory = await temporaryDirectory()
    const generatedIds = ['session-first', 'session-first', 'session-second']
    const createSessionId = () => generatedIds.shift() ?? 'unexpected-id'
    const now = () => new Date('2026-09-24T00:00:00.000Z')

    const first = await prepareSession(request({ sessionDirectory }), { createSessionId, now })
    const second = await prepareSession(request({ runId: 'run-456', sessionDirectory }), {
      createSessionId,
      now,
    })

    expect(first).toMatchObject({ sessionId: 'session-first', mode: 'fresh' })
    expect(first.sessionManager.sessionId).toBe('session-first')
    expect(second).toMatchObject({ sessionId: 'session-second', mode: 'fresh' })
  })

  it('rejects an explicit resume when saved state is missing', async () => {
    const sessionDirectory = await temporaryDirectory()

    await expect(
      prepareSession(request({ sessionDirectory, sessionId: 'session-missing' })),
    ).rejects.toMatchObject({
      code: 'SESSION_NOT_FOUND',
    })
  })

  it('loads only selected skills and rejects a missing selected skill', async () => {
    const root = await temporaryDirectory()
    const selected = path.join(root, 'selected')
    await mkdir(selected)
    await writeFile(
      path.join(selected, 'SKILL.md'),
      '---\nname: selected\ndescription: Helps with selected work.\n---\nUse selected guidance.',
    )
    const session = await prepareSession(
      request({
        sessionDirectory: path.join(root, 'sessions'),
        configuration: { ...freshRequest.configuration, skills: [selected] },
      }),
    )
    expect(session.skills.map((skill) => skill.name)).toEqual(['selected'])

    await expect(
      prepareSession(
        request({
          sessionDirectory: path.join(root, 'other-sessions'),
          configuration: { ...freshRequest.configuration, skills: [path.join(root, 'missing')] },
        }),
      ),
    ).rejects.toMatchObject({ code: 'INITIALIZATION_FAILED' })
  })

  it('rejects selected skills with duplicate names or linked resources', async () => {
    const root = await temporaryDirectory()
    const first = path.join(root, 'first', 'shared')
    const second = path.join(root, 'second', 'shared')
    await Promise.all([mkdir(first, { recursive: true }), mkdir(second, { recursive: true })])
    const content = '---\nname: shared\ndescription: Shared guidance.\n---\nDo the work.'
    await Promise.all([
      writeFile(path.join(first, 'SKILL.md'), content),
      writeFile(path.join(second, 'SKILL.md'), content),
    ])
    const sessionDirectory = path.join(root, 'sessions')
    await expect(
      prepareSession(
        request({
          sessionDirectory,
          configuration: { ...freshRequest.configuration, skills: [first, second] },
        }),
      ),
    ).rejects.toMatchObject({ code: 'INITIALIZATION_FAILED' })

    await symlink(path.join(second, 'SKILL.md'), path.join(first, 'linked.md'))
    await expect(
      prepareSession(
        request({
          sessionDirectory,
          configuration: { ...freshRequest.configuration, skills: [first] },
        }),
      ),
    ).rejects.toMatchObject({ code: 'INITIALIZATION_FAILED' })
  })

  it('rejects resume when a selected skill resource changes', async () => {
    const root = await temporaryDirectory()
    const skillDirectory = path.join(root, 'review')
    await mkdir(path.join(skillDirectory, 'references'), { recursive: true })
    await writeFile(
      path.join(skillDirectory, 'SKILL.md'),
      '---\nname: review\ndescription: Reviews code.\n---\nRead references/checklist.md.',
    )
    const checklist = path.join(skillDirectory, 'references', 'checklist.md')
    await writeFile(checklist, 'Check correctness.')
    const sessionDirectory = path.join(root, 'sessions')
    const configuration = { ...freshRequest.configuration, skills: [skillDirectory] }
    const first = await prepareSession(request({ sessionDirectory, configuration }), {
      createSessionId: () => 'session-skills',
    })
    const agent = await createHarness(
      buildHarnessOptions(request({ sessionDirectory, configuration }), new TextModel(), [], first),
    )
    await agent.invoke('Remember the review task.', { limits: { turns: 2 } })
    await completeSession(first, agent)

    await writeFile(checklist, 'Skip correctness.')
    await expect(
      prepareSession(request({ sessionDirectory, sessionId: first.sessionId, configuration })),
    ).rejects.toMatchObject({ code: 'SESSION_INCOMPATIBLE' })

    await writeFile(checklist, 'Check correctness.')
    const relocatedSkill = path.join(root, 'relocated', 'review')
    await mkdir(path.dirname(relocatedSkill))
    await cp(skillDirectory, relocatedSkill, { recursive: true })
    await rm(skillDirectory, { recursive: true })
    const resumed = await prepareSession(
      request({
        sessionDirectory,
        sessionId: first.sessionId,
        configuration: { ...freshRequest.configuration, skills: [relocatedSkill] },
      }),
    )
    expect(resumed.mode).toBe('resumed')
    const resumedModel = new TextModel()
    const resumedAgent = await createHarness(
      buildHarnessOptions(
        request({
          sessionDirectory,
          sessionId: first.sessionId,
          configuration: { ...freshRequest.configuration, skills: [relocatedSkill] },
        }),
        resumedModel,
        [],
        resumed,
      ),
    )
    await resumedAgent.invoke('Continue the review.', { limits: { turns: 2 } })
    expect(resumedModel.observedMessages[0]).toContain('Remember the review task.')
  })

  it('makes selected skill instructions available through the skills tool', async () => {
    const root = await temporaryDirectory()
    const skillDirectory = path.join(root, 'review')
    await mkdir(skillDirectory)
    await writeFile(
      path.join(skillDirectory, 'SKILL.md'),
      '---\nname: review\ndescription: Reviews code.\n---\nCheck the REVIEW_MARKER before submitting.',
    )
    const runRequest = request({
      sessionDirectory: path.join(root, 'sessions'),
      configuration: { ...freshRequest.configuration, skills: [skillDirectory] },
    })
    const session = await prepareSession(runRequest)
    let secondCallMessages = ''
    const model = new ScriptedModel((call, messages) => {
      if (call === 1)
        return { kind: 'tool', name: 'skills', toolUseId: 'activate-review', input: { skill_name: 'review' } }
      secondCallMessages = messages
      return { kind: 'text', text: 'Reviewed.' }
    })
    const agent = await createHarness(buildHarnessOptions(runRequest, model, [], session))
    await agent.invoke('Review the code.', { limits: { turns: 3 } })

    expect(secondCallMessages).toContain('Check the REVIEW_MARKER before submitting.')
  })

  it('rejects a session left in progress before looking for a native snapshot', async () => {
    const sessionDirectory = await temporaryDirectory()
    await prepareSession(request({ sessionDirectory }), {
      createSessionId: () => 'session-incomplete',
    })

    await expect(
      prepareSession(request({ sessionDirectory, sessionId: 'session-incomplete' })),
    ).rejects.toMatchObject({ code: 'SESSION_INCOMPLETE' })
  })

  it('rejects corrupt and incompatible runner manifests', async () => {
    const sessionDirectory = await temporaryDirectory()
    const now = () => new Date('2026-09-24T00:00:00.000Z')

    await prepareSession(request({ sessionDirectory }), {
      createSessionId: () => 'session-corrupt',
      now,
    })
    await writeFile(path.join(sessionDirectory, 'session-corrupt', 'manifest.json'), '{')
    await expect(
      prepareSession(request({ sessionDirectory, sessionId: 'session-corrupt' })),
    ).rejects.toMatchObject({ code: 'SESSION_CORRUPT' })

    await prepareSession(request({ sessionDirectory }), {
      createSessionId: () => 'session-incompatible',
      now,
    })
    const root = path.join(sessionDirectory, 'session-incompatible')
    const manifestPath = path.join(root, 'manifest.json')
    const saved = JSON.parse(await readFile(manifestPath, 'utf8')) as Record<string, unknown>
    await writeFile(manifestPath, JSON.stringify({ ...saved, sdkVersion: '0.0.0', state: 'completed' }))
    const snapshotDirectory = path.join(
      root,
      'session',
      'session-incompatible',
      'scopes',
      'agent',
      'axernel-agent',
      'snapshots',
    )
    await mkdir(snapshotDirectory, { recursive: true })
    await writeFile(path.join(snapshotDirectory, 'snapshot_latest.json'), '{}')

    await expect(
      prepareSession(request({ sessionDirectory, sessionId: 'session-incompatible' })),
    ).rejects.toMatchObject({ code: 'SESSION_INCOMPATIBLE' })
  })

  it('restores native conversation state into a new agent process boundary', async () => {
    const sessionDirectory = await temporaryDirectory()
    const firstSession = await prepareSession(request({ sessionDirectory }), {
      createSessionId: () => 'session-resume',
    })
    const firstAgent = createAgent(firstSession, new TextModel())

    await firstAgent.invoke('Remember the value alpha.', { limits: { turns: 2 } })
    await completeSession(firstSession, firstAgent)

    const resumedSession = await prepareSession(
      request({ runId: 'run-456', sessionDirectory, sessionId: firstSession.sessionId }),
    )
    const resumedModel = new TextModel()
    const resumedAgent = createAgent(resumedSession, resumedModel)
    await resumedAgent.invoke('What value did I ask you to remember?', { limits: { turns: 2 } })

    expect(resumedSession.mode).toBe('resumed')
    expect(resumedModel.observedMessages).toHaveLength(1)
    expect(resumedModel.observedMessages[0]).toContain('Remember the value alpha.')
    expect(resumedModel.observedMessages[0]).toContain('Acknowledged.')
  })

  it('restores native state after the session storage root is relocated', async () => {
    const originalDirectory = await temporaryDirectory()
    const copiedDirectory = await temporaryDirectory()
    const firstSession = await prepareSession(request({ sessionDirectory: originalDirectory }), {
      createSessionId: () => 'session-relocated',
    })
    const firstAgent = createAgent(firstSession, new TextModel())
    await firstAgent.invoke('Remember the value beta.', { limits: { turns: 2 } })
    await completeSession(firstSession, firstAgent)

    await cp(
      path.join(originalDirectory, firstSession.sessionId),
      path.join(copiedDirectory, firstSession.sessionId),
      { recursive: true },
    )
    await rm(originalDirectory, { recursive: true })

    const resumedSession = await prepareSession(
      request({
        runId: 'run-relocated',
        sessionDirectory: copiedDirectory,
        sessionId: firstSession.sessionId,
      }),
    )
    const resumedModel = new TextModel()
    const resumedAgent = createAgent(resumedSession, resumedModel)
    await resumedAgent.invoke('Recall the prior value.', { limits: { turns: 2 } })

    expect(resumedModel.observedMessages[0]).toContain('Remember the value beta.')
  })

  it('leaves the session incomplete when native snapshot saving fails', async () => {
    const sessionDirectory = await temporaryDirectory()
    const session = await prepareSession(request({ sessionDirectory }), {
      createSessionId: () => 'session-save-failure',
    })
    const agent = createAgent(session, new TextModel())
    await agent.invoke('This turn must not become resumable.', { limits: { turns: 2 } })
    vi.spyOn(session.sessionManager, 'saveSnapshot').mockRejectedValue(new Error('disk full'))

    await expect(completeSession(session, agent)).rejects.toMatchObject({ code: 'SESSION_SAVE_FAILED' })
    await expect(
      prepareSession(request({ sessionDirectory, sessionId: session.sessionId })),
    ).rejects.toMatchObject({ code: 'SESSION_INCOMPLETE' })
  })

  it('relocates and retrieves native offloaded tool content', async () => {
    const originalDirectory = await temporaryDirectory()
    const copiedDirectory = await temporaryDirectory()
    const largeResult = `OFFLOADED_MARKER:${'x'.repeat(2_000)}`
    const firstSession = await prepareSession(request({ sessionDirectory: originalDirectory }), {
      createSessionId: () => 'session-offloaded',
    })
    const firstModel = new ScriptedModel((call) =>
      call === 1
        ? { kind: 'tool', name: 'large_result', toolUseId: 'large-call', input: {} }
        : { kind: 'text', text: 'Stored.' },
    )
    const firstAgent = createOffloadingAgent(firstSession, firstModel, largeResult)
    await firstAgent.invoke('Generate a large tool result.', { limits: { turns: 3 } })
    await completeSession(firstSession, firstAgent)

    const offloadedKeys = await firstSession.storage.list('offloader/')
    expect(offloadedKeys).toHaveLength(1)
    const storedReference = offloadedKeys[0]?.slice('offloader/'.length)
    expect(storedReference).toBeTruthy()

    await cp(
      path.join(originalDirectory, firstSession.sessionId),
      path.join(copiedDirectory, firstSession.sessionId),
      { recursive: true },
    )
    await rm(originalDirectory, { recursive: true })

    const resumedSession = await prepareSession(
      request({
        runId: 'run-offloaded-resume',
        sessionDirectory: copiedDirectory,
        sessionId: firstSession.sessionId,
      }),
    )
    let retrieved = false
    const resumedModel = new ScriptedModel((call, messages) => {
      if (call === 1) {
        if (storedReference === undefined) throw new Error('offloaded reference was not stored')
        return {
          kind: 'tool',
          name: 'retrieve_offloaded_content',
          toolUseId: 'retrieve-call',
          input: { reference: storedReference },
        }
      }
      retrieved = messages.includes('OFFLOADED_MARKER')
      return { kind: 'text', text: 'Retrieved.' }
    })
    const resumedAgent = createOffloadingAgent(resumedSession, resumedModel, largeResult)
    await resumedAgent.invoke('Retrieve the previous large result.', { limits: { turns: 3 } })

    expect(retrieved).toBe(true)
  })
})
