export const freshRequest = {
  protocolVersion: 2,
  runId: 'run-123',
  sessionDirectory: '/runtime/sessions',
  workingDirectory: '/workspace',
  configuration: {
    instructions: 'Create the report and submit the outcome.',
    outputSchema: {
      type: 'object',
      properties: { summary: { type: 'string' } },
      required: ['summary'],
      additionalProperties: false,
    },
    mcpServers: {},
  },
  submission: {
    runtimeExecutable: '/opt/axernel/agent-runtime',
    supervisorUrl: 'http://127.0.0.1:8080',
  },
  artifacts: {
    directory: '/workspace/artifacts/run-123',
    requirements: [{ name: 'report', fileName: 'report.md', mediaType: 'text/markdown', required: true }],
  },
  input: { data: { task: 'Inspect the repository.' } },
  model: {
    baseUrl: 'https://gateway.example/v1',
    modelId: 'provider/model',
    apiKeyEnvironmentVariable: 'BIFROST_MODEL_KEY',
    maxOutputTokens: 4096,
  },
  limits: { maxSteps: 50 },
}

export const envelope = {
  protocolVersion: 2,
  runId: 'run-123',
  sequence: 1,
  timestamp: '2026-09-23T12:00:00.000Z',
}

export const completedEvent = {
  ...envelope,
  type: 'execution.finished',
  status: 'completed',
  sessionId: 'session-123',
  submission: { attempt: 2, outcome: 'result' },
  durationMs: 1200,
  steps: 4,
  usage: { status: 'unavailable', reason: 'Provider usage was not observed.' },
  history: { status: 'complete' },
  sessionState: { status: 'ready' },
  cleanupErrors: [],
}
