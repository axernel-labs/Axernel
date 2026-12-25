import type { AgentSpec } from '@/api/agents'
import { AgentHarness } from '@/api/contract'
import { agentManifest, CALL_LANGUAGES, callCode, importCommand, INSTALL_COMMANDS, type AgentCall } from './agent-code'

const EXAMPLE_INPUT = { document: '...' }

const EXAMPLE_SPEC: AgentSpec = {
  harness: AgentHarness.pi,
  instructions: 'Review the document against the checklist.\nList each problem with where it is and how to fix it.',
  inputSchema: { type: 'object', required: ['document'], properties: { document: { type: 'string' } } },
  outputSchema: { type: 'object', required: ['problems'], properties: { problems: { type: 'array', items: { type: 'string' } } } },
  limits: { maxSteps: 50, timeoutMinutes: 15 },
  mcpConnections: [],
  skillBundles: [],
  environmentSecrets: [],
  artifacts: [],
}

/** What a coding agent needs to write an agent file, import it here and call
 *  it, with this project's own ids and names already in it. */
export function codingAgentPrompt({ project, model, environment, connections }: { project: AgentCall['project']; model: string; environment: string; connections: string[] }): string {
  const call: AgentCall = { project, agent: { id: 'AGENT_ID', name: 'my-agent' }, session: { agentVersionId: '' }, run: { input: { data: EXAMPLE_INPUT } } }
  const examples = CALL_LANGUAGES.flatMap(({ value, label }) => (value === 'http' ? [] : [`${label}: ${INSTALL_COMMANDS[value]}\n\n${callCode(call, value)}`]))
  return [
    'Create an Axernel agent in this repository.',
    '1. Ask me what the agent should do, what it takes in and what it must return.',
    `2. Write it to agent.yaml in this format:\n\n${agentManifest({ name: 'my-agent', description: 'Reviews a document against a checklist.', model, environment }, EXAMPLE_SPEC)}`,
    ...(connections.length > 0 ? [`MCP connections it can use: ${connections.join(', ')}.`] : []),
    `3. Import it. Run axernel login first if I am not signed in.\n\n${importCommand(project.id)}`,
    `4. Call it from our code, with the agent ID from step 3. AXERNEL_URL and AXERNEL_API_TOKEN must be set. Use the SDK for the language this repository is written in.`,
    ...examples,
  ].join('\n\n')
}
