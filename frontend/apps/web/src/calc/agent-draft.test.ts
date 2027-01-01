import { describe, expect, it } from 'vitest'
import type { Agent } from '@/api/agents'
import { AgentBuiltinTools as BuiltinTool, AgentHarness } from '@/api/contract'
import {
  agentDraftProblems,
  artifactsProblem,
  blankAgentDraft,
  createAgentRequestFromDraft,
  draftFromAgent,
  mcpConnectionsProblem,
  secretsProblem,
  skillBundlesProblem,
  updateAgentRequestFromDraft,
  type AgentDraft,
} from './agent-draft'

function completeDraft(overrides: Partial<AgentDraft> = {}): AgentDraft {
  return {
    ...blankAgentDraft(),
    name: 'release-notes',
    configuredModelId: 'model-1',
    environmentId: 'environment-1',
    environmentVersionId: 'environment-version-1',
    instructions: 'Write the release notes.',
    ...overrides,
  }
}

function agent(): Agent {
  return {
    id: 'agent-1',
    projectId: 'project-1',
    name: 'release-notes',
    description: 'Drafts release notes.',
    currentVersion: {
      id: 'version-1',
      version: 2,
      configuredModelId: 'model-1',
      environmentVersionId: 'environment-version-1',
      spec: {
        harness: AgentHarness.strands,
        instructions: 'Write the release notes.',
        outputSchema: { type: 'object' },
        modelSettings: { maxOutputTokens: 2048 },
        limits: { maxSteps: 40, timeoutMinutes: 10 },
        skillBundles: [{ name: 'changelog', version: 3 }],
        mcpConnections: [
          { connectionName: 'github', allowedTools: ['*'] },
          { connectionName: 'linear', allowedTools: ['search', 'read'] },
        ],
        environmentSecrets: [{ variable: 'GITHUB_TOKEN', secretId: 'secret-1', version: 1, key: 'token' }],
        artifacts: [{ name: 'notes', fileName: 'notes.md', required: true }],
      },
      createdAt: '2026-12-01T09:00:00Z',
    },
    createdAt: '2026-12-01T09:00:00Z',
    updatedAt: '2026-12-01T09:00:00Z',
  }
}

describe('agentDraftProblems', () => {
  it('finds nothing wrong with a complete draft', () => {
    expect(agentDraftProblems(completeDraft())).toEqual({})
  })

  it('asks for every required field of a blank draft at once', () => {
    expect(Object.keys(agentDraftProblems(blankAgentDraft()))).toEqual(['name', 'configuredModelId', 'environmentVersionId', 'instructions'])
  })

  it.each([
    ['input schema that does not parse', { inputSchemaText: '{' }, 'inputSchema'],
    ['output schema that is not an object', { outputSchemaText: '[]' }, 'outputSchema'],
    ['fractional step limit', { maxSteps: 2.5 }, 'maxSteps'],
    ['zero minute timeout', { timeoutMinutes: 0 }, 'timeoutMinutes'],
    ['output token override that is not a number', { maxOutputTokensText: 'many' }, 'maxOutputTokens'],
  ])('refuses an %s', (_, overrides, field) => {
    expect(agentDraftProblems(completeDraft(overrides))).toHaveProperty(field)
  })

  it('takes a blank input schema as no input schema', () => {
    expect(agentDraftProblems(completeDraft({ inputSchemaText: '  ' }))).toEqual({})
  })
})

describe('the list problems', () => {
  it('names a skill listed twice', () => {
    expect(skillBundlesProblem([{ name: 'changelog', version: 1 }, { name: 'changelog', version: 2 }])).toBe('Skill changelog is listed more than once.')
  })

  it('asks for tool names when a connection does not allow all of them', () => {
    expect(mcpConnectionsProblem([{ connectionName: 'github', allTools: false, toolsText: ' ' }])).toBe('List the tools github may use, or allow all of them.')
  })

  it.each([
    ['1TOKEN', 'Each variable is letters, digits and underscores, and does not start with a digit.'],
    ['AXERNEL_TOKEN', 'AXERNEL_TOKEN starts with AXERNEL_, which the platform reserves.'],
  ])('refuses the variable name %s', (variable, problem) => {
    expect(secretsProblem([{ variable, secretId: 'secret-1', version: 1, key: 'token' }])).toBe(problem)
  })

  it('names a file two artifacts both write', () => {
    expect(
      artifactsProblem([
        { name: 'notes', fileName: 'out.md', mediaType: '', required: true },
        { name: 'summary', fileName: 'out.md', mediaType: '', required: false },
      ]),
    ).toBe('File out.md is named by more than one artifact.')
  })
})

describe('artifact collection', () => {
  it('starts with no collection and leaves blank limits out of a dynamic policy', () => {
    const draft = completeDraft()
    expect(draft.artifactMode).toBe('none')
    expect(createAgentRequestFromDraft(draft).spec).not.toHaveProperty('dynamicArtifacts')

    draft.artifactMode = 'dynamic'
    expect(createAgentRequestFromDraft(draft).spec.dynamicArtifacts).toEqual({})
  })

  it.each([{}, { minFiles: 0 }, { minFiles: 1, maxFiles: 5 }])('keeps %j when editing instructions', (policy) => {
    const loaded = agent()
    loaded.currentVersion.spec.artifacts = []
    loaded.currentVersion.spec.dynamicArtifacts = policy
    const draft = draftFromAgent(loaded, 'environment-1')
    expect(draft.artifactMode).toBe('dynamic')
    draft.instructions = 'Write a summary.'
    expect(updateAgentRequestFromDraft(draft, 2).spec.dynamicArtifacts).toEqual(policy)
  })

  it('validates and sends only the selected mode', () => {
    const draft = draftFromAgent(agent(), 'environment-1')
    expect(draft.artifactMode).toBe('declared')
    draft.maxFilesText = '0'
    expect(agentDraftProblems(draft)).toEqual({})

    draft.artifactMode = 'dynamic'
    draft.maxFilesText = '5'
    expect(updateAgentRequestFromDraft(draft, 2).spec).toMatchObject({ artifacts: [], dynamicArtifacts: { maxFiles: 5 } })

    draft.artifactMode = 'none'
    const { spec } = updateAgentRequestFromDraft(draft, 2)
    expect(spec.artifacts).toEqual([])
    expect(spec).not.toHaveProperty('dynamicArtifacts')

    draft.artifactMode = 'declared'
    expect(updateAgentRequestFromDraft(draft, 2).spec).toEqual(agent().currentVersion.spec)
  })

  it('requires a row in declared mode', () => {
    expect(agentDraftProblems(completeDraft({ artifactMode: 'declared' })).artifacts).toBeDefined()
  })

  it.each([
    ['-1', '', 'minFiles'],
    ['1.5', '', 'minFiles'],
    ['', '0', 'maxFiles'],
    ['', 'two', 'maxFiles'],
    ['5', '4', 'maxFiles'],
  ])('flags invalid limits %s to %s', (minFilesText, maxFilesText, field) => {
    const draft = completeDraft({ artifactMode: 'dynamic', minFilesText, maxFilesText })
    expect(agentDraftProblems(draft)).toHaveProperty(field)
  })
})

describe('requests from a draft', () => {
  it('leaves the tool selection to the runner for a new agent', () => {
    expect(createAgentRequestFromDraft(completeDraft()).spec).not.toHaveProperty('builtinTools')
  })

  it('sends an empty selection when all built-in tools are disabled', () => {
    expect(createAgentRequestFromDraft(completeDraft({ builtinTools: [] })).spec.builtinTools).toEqual([])
  })

  it.each([
    { tools: [] },
    { tools: [BuiltinTool.read, BuiltinTool.update_tasks] },
  ])('keeps the built-in tools $tools when editing instructions', ({ tools }) => {
    const loaded = agent()
    loaded.currentVersion.spec.builtinTools = tools
    const draft = draftFromAgent(loaded, 'environment-1')
    draft.instructions = 'Summarize the changes.'
    expect(updateAgentRequestFromDraft(draft, loaded.currentVersion.version).spec.builtinTools).toEqual(tools)
  })

  it('defaults new agents to Pi and lets the user choose Strands', () => {
    expect(createAgentRequestFromDraft(completeDraft()).spec.harness).toBe(AgentHarness.pi)
    expect(createAgentRequestFromDraft(completeDraft({ harness: AgentHarness.strands })).spec.harness).toBe(AgentHarness.strands)
  })

  it('can switch an existing Strands agent to Pi', () => {
    const loaded = agent()
    const draft = draftFromAgent(loaded, 'environment-1')
    expect(draft.harness).toBe(AgentHarness.strands)
    draft.harness = AgentHarness.pi
    expect(updateAgentRequestFromDraft(draft, loaded.currentVersion.version).spec.harness).toBe(AgentHarness.pi)
  })

  it('sends the whole spec back unchanged when nothing was edited', () => {
    const loaded = agent()
    const request = updateAgentRequestFromDraft(draftFromAgent(loaded, 'environment-1'), loaded.currentVersion.version)
    expect(request).toEqual({
      baseVersion: 2,
      name: loaded.name,
      description: loaded.description,
      configuredModelId: 'model-1',
      environmentVersionId: 'environment-version-1',
      spec: loaded.currentVersion.spec,
    })
  })

  it('leaves out an input schema and model settings that were left blank', () => {
    const { spec } = createAgentRequestFromDraft(completeDraft())
    expect(spec).not.toHaveProperty('inputSchema')
    expect(spec).not.toHaveProperty('modelSettings')
  })

  it('splits allowed tools on lines and commas', () => {
    const { spec } = createAgentRequestFromDraft(completeDraft({ mcpConnections: [{ connectionName: 'linear', allTools: false, toolsText: 'search,\nread\n' }] }))
    expect(spec.mcpConnections).toEqual([{ connectionName: 'linear', allowedTools: ['search', 'read'] }])
  })
})
