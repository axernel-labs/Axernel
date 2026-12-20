import { useCallback, useEffect, useState } from 'react'
import { Play } from 'lucide-react'
import { Link } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { listAllConfiguredModels, type ConfiguredModel } from '@/api/configured-models'
import { RunStatusPhase, SessionSort } from '@/api/contract'
import { listAllEnvironments, type Environment } from '@/api/environments'
import { listAllMCPAuthorizations } from '@/api/mcp-authorizations'
import { listAllMCPConnections, type MCPConnection } from '@/api/mcp-connections'
import { listSessions } from '@/api/sessions'
import { listAllSkillBundles, type SkillBundle } from '@/api/skill-bundles'
import { listAPITokens } from '@/api/users'
import { codingAgentPrompt } from '@/calc/coding-agent-prompt'
import { tokenState } from '@/calc/api-token-draft'
import { countOf } from '@/calc/count-of'
import { arrangeAgents, authorizationFailed, lastRunSummary, type LastRun } from '@/calc/last-runs'
import { DataListSkeleton, EmptyState, PageHeader, relativeAge } from '@/components/branded'
import { FirstAgent } from '@/components/home/first-agent'
import { NeedsAttention, type BrokenAuthorization } from '@/components/home/needs-attention'
import { RunFromCode } from '@/components/home/run-from-code'
import { SetupStrip, type SetupItem } from '@/components/home/setup-strip'
import { RunWord } from '@/components/sessions/session-rows'
import { Button } from '@/components/ui/button'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { useCurrentProject } from '@/contexts/current-project-context'
import { needsAuthorization } from '@/hooks/use-agent-call'
import { readLastRun, useLastRuns } from '@/hooks/use-last-runs'
import { mapBounded } from '@/lib/map-bounded'
import { agentPath, organisationSettingsPath, ROUTES, runAgentPath } from '@/lib/routes'

const RECENT_AGENTS = 6
const FAILURES_SHOWN = 3
// ponytail: failures are looked for in the newest 25 sessions, one read each;
// ask the platform for them once it can filter sessions by how they ended.
const SESSIONS_READ = 25

type Setup = { models: ConfiguredModel[]; environments: Environment[]; connections: MCPConnection[]; skills: SkillBundle[]; tokens: number }
type Loaded = { status: 'loading' } | { status: 'error' } | ({ status: 'ready'; agents: Agent[] } & Setup)

async function load(organisationId: string): Promise<Loaded> {
  const [agents, models, environments, connections, skills, tokens] = await Promise.all([
    listAllAgents(),
    listAllConfiguredModels(),
    listAllEnvironments(),
    listAllMCPConnections(),
    listAllSkillBundles(),
    listAPITokens(organisationId),
  ])
  const now = new Date()
  return { status: 'ready', agents, models, environments, connections, skills, tokens: tokens.items.filter((token) => tokenState(token, now) === 'active').length }
}

async function recentFailures(): Promise<LastRun[]> {
  const { items } = await listSessions({ sort: SessionSort.SESSION_SORT_NEWEST }, 1, SESSIONS_READ)
  const last = await mapBounded(items, readLastRun)
  return last.filter(({ run }) => run?.status.phase === RunStatusPhase.Failed).slice(0, FAILURES_SHOWN)
}

async function brokenAuthorizations(connections: MCPConnection[]): Promise<BrokenAuthorization[]> {
  const found = await mapBounded(connections.filter(needsAuthorization), async (connection) => {
    const authorizations = await listAllMCPAuthorizations(connection.id).catch(() => [])
    return authorizations.filter(authorizationFailed).map(({ id, name }) => ({ id, name, connectionId: connection.id, connectionName: connection.name }))
  })
  return found.flat()
}

/** "openrouter, gemini and 2 more": enough to recognise, never a wall. */
function someNames(items: { name: string }[]): string {
  const [first, second, ...rest] = items.map(({ name }) => name)
  if (!second) return first ?? ''
  return rest.length > 0 ? `${first}, ${second} and ${rest.length} more` : `${first}, ${second}`
}

function setupItems({ models, environments, connections, skills, tokens }: Setup, broken: number): SetupItem[] {
  return [
    { title: 'Environments', value: countOf(environments.length, 'environment'), detail: someNames(environments), to: ROUTES.environments },
    { title: 'Models', value: models.length ? countOf(models.length, 'model') : 'None yet', detail: someNames(models) || 'Add one to run agents', to: organisationSettingsPath('models'), tone: models.length ? undefined : 'warn' },
    { title: 'MCP connections', value: countOf(connections.length, 'connection'), detail: broken ? `${broken} need attention` : someNames(connections) || 'None yet', to: ROUTES.mcpConnections, tone: broken ? 'warn' : undefined },
    { title: 'Skills', value: countOf(skills.length, 'skill'), detail: someNames(skills) || 'None yet', to: ROUTES.skills },
    { title: 'API tokens', value: tokens ? countOf(tokens, 'token') : 'None yet', detail: tokens ? 'Yours, for the SDK and CLI' : 'Create one for your code', to: ROUTES.apiTokens },
  ]
}

const NO_AGENTS: Agent[] = []

/** `/home`: what is set up, what needs a person, and the way to an agent from here and from code. */
export function HomePage() {
  const organisation = useCurrentOrganisation().organisation!
  const project = useCurrentProject().project!
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [failures, setFailures] = useState<LastRun[]>([])
  const [broken, setBroken] = useState<BrokenAuthorization[]>([])
  const agents = loaded.status === 'ready' ? loaded.agents : NO_AGENTS
  const { lastRuns, failed: lastRunsFailed } = useLastRuns(agents)

  const reload = useCallback(() => {
    setLoaded({ status: 'loading' })
    load(organisation.id).then(
      (next) => {
        setLoaded(next)
        if (next.status === 'ready') brokenAuthorizations(next.connections).then(setBroken, () => {})
      },
      () => setLoaded({ status: 'error' }),
    )
    recentFailures().then(setFailures, () => {})
  }, [organisation.id])

  // `ProjectGate` remounts this page when the project changes, so it loads afresh.
  useEffect(reload, [reload])

  // Without their runs, the agents are still listed, by name.
  const recent = lastRuns ? arrangeAgents(agents, lastRuns, 'all', 'recent').slice(0, RECENT_AGENTS) : lastRunsFailed ? agents.slice(0, RECENT_AGENTS) : null

  return (
    <>
      <PageHeader
        eyebrow={`Project in ${organisation.name}`}
        title={project.name}
        subtitle="Set up your agents here, then run them from your code."
        actions={
          <>
            {agents.length > 0 && (
              <Button asChild variant="outline">
                <Link to={ROUTES.runAgent}>
                  <Play /> Run an agent
                </Link>
              </Button>
            )}
            <Button asChild>
              <Link to={ROUTES.newAgent}>New agent</Link>
            </Button>
          </>
        }
      />
      {loaded.status === 'loading' && <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />}
      {loaded.status === 'error' && <EmptyState title="Home could not be loaded" action={<Button variant="outline" onClick={reload}>Try again</Button>} />}
      {loaded.status === 'ready' && (
        <>
          <SetupStrip items={setupItems(loaded, broken.length)} />
          <NeedsAttention failures={failures} authorizations={broken} agentNames={new Map(agents.map(({ id, name }) => [id, name]))} />
          {agents.length === 0 ? (
            <FirstAgent
              organisationName={organisation.name}
              prompt={codingAgentPrompt({
                project,
                model: loaded.models[0]?.name ?? 'MODEL_NAME',
                environment: loaded.environments[0]?.name ?? 'ENVIRONMENT_NAME',
                connections: loaded.connections.map(({ name }) => name),
              })}
            />
          ) : (
            <div className="mt-10 grid gap-10 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
              <section aria-labelledby="recent-agents" className="min-w-0">
                <div className="mb-1.5 flex items-center justify-between">
                  <h2 id="recent-agents" className="text-title font-semibold">
                    {lastRunsFailed ? 'Agents' : 'Recently run agents'}
                  </h2>
                  <Button asChild variant="ghost" size="sm">
                    <Link to={ROUTES.agents}>{`All ${agents.length}`}</Link>
                  </Button>
                </div>
                {recent ? (
                  <ul>
                    {recent.map((agent) => {
                      const last = lastRuns?.get(agent.id)
                      const { at } = lastRunSummary(last)
                      return (
                        <li key={agent.id} className="flex items-center gap-3 border-t border-border-subtle py-2.5">
                          <div className="min-w-0 flex-1">
                            <Link to={agentPath(agent.id)} className="block truncate text-name font-medium text-foreground hover:underline">
                              {agent.name}
                            </Link>
                            {lastRuns && (
                              <span className="flex items-center gap-2 text-meta text-fg-muted">
                                <RunWord last={last} />
                                {at && relativeAge(at)}
                              </span>
                            )}
                          </div>
                          <Button asChild variant="outline">
                            <Link to={runAgentPath(agent.id)} aria-label={`Run ${agent.name}`}>
                              Run
                            </Link>
                          </Button>
                        </li>
                      )
                    })}
                  </ul>
                ) : (
                  <DataListSkeleton columns="minmax(0,1fr)" shape={[[{ w: 160, h: 4 }, { w: 100, h: 3 }]]} rows={3} />
                )}
              </section>
              <RunFromCode agents={agents} />
            </div>
          )}
        </>
      )}
    </>
  )
}
