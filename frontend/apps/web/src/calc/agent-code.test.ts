import { describe, expect, it } from 'vitest'
import { AgentHarness } from '@/api/contract'
import { agentManifest, callCode, type AgentCall } from './agent-code'

function call(over: Partial<AgentCall> = {}): AgentCall {
  return {
    project: { id: 'p-1', name: 'Default' },
    agent: { id: 'a-1', name: 'triage' },
    session: { agentVersionId: 'v-1' },
    run: { input: { data: { issue: 12 } } },
    ...over,
  }
}

const everySetting = call({
  session: {
    agentVersionId: 'v-1',
    computeIdleTimeoutMinutes: 0,
    checkpointEnabled: false,
    attachments: [{ fileId: 'f-1', description: 'The figures' }],
    mcpCredentials: [{ connectionName: 'github', authorizationId: 'z-1' }],
    secrets: { DB_URL: 'postgres://hunter2' },
  },
  run: { input: { data: { urgent: true, owner: null } }, timeoutMinutes: 5 },
  names: { 'f-1': 'report.csv' },
})

it('says every setting that was chosen in Python', () => {
  expect(callCode(everySetting, 'python')).toBe(`import os

from axernel import Attachment, Axernel, MCPCredentials, SessionParams

with Axernel() as client:
    project = client.projects.default()

    # One session per conversation or customer
    session = project.sessions.create(SessionParams(
        # triage
        agent_id="a-1",
        mcp_credentials=[
            MCPCredentials(connection_name="github", authorization_id="z-1"),
        ],
        compute_idle_timeout_minutes=0,
        checkpoint_enabled=False,
        attachments=[
            Attachment(file_id="f-1", description="The figures"),  # report.csv
        ],
        secrets={
            "DB_URL": os.environ["DB_URL"],
        },
    ))

    run = session.runs.create(
        input={
            "urgent": True,
            "owner": None,
        },
        timeout_minutes=5,
    )

    finished = run.wait()
    session.close()`)
})

it('says every setting that was chosen in TypeScript', () => {
  expect(callCode(everySetting, 'typescript')).toBe(`import { Axernel } from "axernel";

const client = new Axernel();
const project = await client.projects.default();

// One session per conversation or customer
const session = await project.sessions.create({
  agentId: "a-1", // triage
  mcpCredentials: [
    { connectionName: "github", authorizationId: "z-1" },
  ],
  computeIdleTimeoutMinutes: 0,
  checkpointEnabled: false,
  attachments: [
    { fileId: "f-1", description: "The figures" }, // report.csv
  ],
  secrets: {
    DB_URL: process.env.DB_URL!,
  },
});

const run = await session.runs.create({
  input: {
    urgent: true,
    owner: null,
  },
  timeoutMinutes: 5,
});

const finished = await run.wait();
await session.close();`)
})

describe('callCode in Go', () => {
  it('sends the same input, to the agent by id', () => {
    const code = callCode(call(), 'go')
    expect(code).toContain('client.Projects.Default(ctx)')
    expect(code).toContain('AgentID: "a-1", // triage')
    expect(code).toContain('Input: map[string]any{\n\t\t"issue": 12,\n\t},')
  })

  it('finds a project that is not the default one by its name', () => {
    expect(callCode(call({ project: { id: 'p-2', name: 'Support "EU"' } }), 'go')).toContain('client.Projects.Find(ctx, "Support \\"EU\\"")')
  })

  it('says every session and run setting that was chosen', () => {
    const code = callCode(
      call({
        session: {
          agentVersionId: 'v-1',
          computeIdleTimeoutMinutes: 0,
          checkpointEnabled: false,
          attachments: [{ fileId: 'f-1', description: 'The figures' }],
          mcpCredentials: [{ connectionName: 'github', authorizationId: 'z-1' }],
        },
        run: { input: { data: {} }, timeoutMinutes: 5 },
        names: { 'f-1': 'report.csv' },
      }),
      'go',
    )
    expect(code).toContain('ComputeIdleTimeoutMinutes: new(0),')
    expect(code).toContain('DisableCheckpoints: true,')
    expect(code).toContain('{FileID: "f-1", Description: "The figures"}, // report.csv')
    expect(code).toContain('{ConnectionName: "github", AuthorizationID: "z-1"},')
    expect(code).toContain('TimeoutMinutes: 5,')
  })
})

describe('callCode over HTTP', () => {
  it('sends the two bodies the console sends', () => {
    const code = callCode(call(), 'http')
    expect(code).toContain('"$AXERNEL_URL/api/v1/projects/p-1/sessions"')
    expect(code).toContain('"agentVersionId": "v-1"')
    expect(code).toContain('Idempotency-Key')
  })

  it('keeps a single quote in the input inside the shell string', () => {
    expect(callCode(call({ run: { input: { data: { q: "what's new" } } } }), 'http')).toContain("what'\\''s new")
  })
})

it.each(['python', 'typescript', 'go', 'http'] as const)('never writes a session secret into the %s code', (language) => {
  const code = callCode(call({ session: { agentVersionId: 'v-1', secrets: { DB_URL: 'postgres://hunter2' } } }), language)
  expect(code).toContain('DB_URL')
  expect(code).not.toContain('hunter2')
})

it('writes an agent as a file, without the lists it leaves empty', () => {
  const file = agentManifest(
    { name: 'triage', description: '', model: 'Claude Sonnet', environment: 'python' },
    {
      harness: AgentHarness.pi,
      instructions: 'Sort issues.',
      outputSchema: { type: 'object' },
      limits: { maxSteps: 50, timeoutMinutes: 15 },
      mcpConnections: [],
      skillBundles: [],
      environmentSecrets: [],
      artifacts: [],
    },
  )
  expect(file).toBe('version: v1\nname: triage\nmodel: Claude Sonnet\nenvironment: python\nspec:\n  harness: pi\n  instructions: Sort issues.\n  outputSchema:\n    type: object\n  limits:\n    maxSteps: 50\n    timeoutMinutes: 15')
})
