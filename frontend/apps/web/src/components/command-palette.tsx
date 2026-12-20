import { useEffect, useState } from 'react'
import { useMatch, useNavigate } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { SessionSort } from '@/api/contract'
import { listAllConfiguredModels } from '@/api/configured-models'
import { listAllEnvironments } from '@/api/environments'
import { listAllMCPConnections, type MCPConnection } from '@/api/mcp-connections'
import { setCurrentProjectId } from '@/api/scope'
import { listSessions, type Session } from '@/api/sessions'
import { codingAgentPrompt } from '@/calc/coding-agent-prompt'
import { apiTokensItem, navGroups } from '@/components/nav-items'
import { CommandDialog, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command'
import { matchesShortcut } from '@/components/ui/kbd'
import { toast } from '@/components/ui/use-toast'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { useCurrentProject } from '@/contexts/current-project-context'
import { useDebounced } from '@/hooks/use-debounced'
import { copyText } from '@/lib/clipboard'
import { agentPath, editAgentPath, mcpConnectionPath, organisationSettingsPath, projectSettingsPath, ROUTES, runAgentPath, sessionPath } from '@/lib/routes'

const PAGES = [...navGroups.flatMap((group) => group.items), apiTokensItem]

const SETTINGS = [
  { label: 'Project members', to: projectSettingsPath('members') },
  { label: 'Projects', to: organisationSettingsPath('projects') },
  { label: 'Model providers', to: organisationSettingsPath('models') },
  { label: 'Compute', to: organisationSettingsPath('compute') },
  { label: 'Organisation members', to: organisationSettingsPath('members') },
]

const SESSIONS_SHOWN = 6

type Hit = { key: string; label: string; detail?: string; run: () => void }

/** ⌘K: jump to a page, an agent, a session, a connection or a project. What
 *  you can do to the agent on screen comes first. */
export function CommandPalette({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (matchesShortcut(event, 'mod+k')) {
        event.preventDefault()
        onOpenChange(!open)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [open, onOpenChange])

  return (
    <CommandDialog open={open} onOpenChange={onOpenChange} title="Search" description="Find an agent, session, connection or project">
      <PaletteBody onDone={() => onOpenChange(false)} />
    </CommandDialog>
  )
}

/** Mounted each time the palette opens, so it reads fresh lists. A list that
 *  fails to load leaves its group out; the pages are always there. */
function PaletteBody({ onDone }: { onDone: () => void }) {
  const navigate = useNavigate()
  const { organisation } = useCurrentOrganisation()
  const { project, projects } = useCurrentProject()
  const onScreen = useMatch(ROUTES.agent)?.params.agentId
  const [query, setQuery] = useState('')
  const [agents, setAgents] = useState<Agent[]>([])
  const [connections, setConnections] = useState<MCPConnection[]>([])
  const [sessions, setSessions] = useState<Session[]>([])
  const search = useDebounced(query.trim(), 200)
  const projectId = project?.id

  useEffect(() => {
    if (projectId) listAllAgents().then(setAgents, () => {})
    listAllMCPConnections().then(setConnections, () => {})
  }, [projectId])

  useEffect(() => {
    if (!projectId) return
    let cancelled = false
    listSessions({ search: search || undefined, sort: SessionSort.SESSION_SORT_NEWEST }, 1, SESSIONS_SHOWN).then(
      (page) => {
        if (!cancelled) setSessions(page.items)
      },
      () => {},
    )
    return () => {
      cancelled = true
    }
  }, [projectId, search])

  const go = (to: string) => () => {
    onDone()
    navigate(to)
  }
  async function copyPrompt() {
    onDone()
    try {
      const [models, environments] = await Promise.all([listAllConfiguredModels(), listAllEnvironments()])
      await copyText(codingAgentPrompt({
        project: project!,
        model: models[0]?.name ?? 'MODEL_NAME',
        environment: environments[0]?.name ?? 'ENVIRONMENT_NAME',
        connections: connections.map(({ name }) => name),
      }))
      toast({ title: 'Prompt copied. Paste it into your coding agent.', variant: 'success' })
    } catch (error) {
      toast({ title: 'The prompt was not copied', description: (error as Error).message, variant: 'destructive' })
    }
  }
  const current = agents.find((agent) => agent.id === onScreen)

  const groups: { heading: string; hits: Hit[] }[] = [
    {
      heading: 'Actions',
      hits: [
        ...(current
          ? [
            { key: 'run-current', label: `Run ${current.name}`, run: go(runAgentPath(current.id)) },
            { key: 'edit-current', label: `Edit ${current.name}`, run: go(editAgentPath(current.id)) },
          ]
          : []),
        { key: 'new-agent', label: 'New agent', run: go(ROUTES.newAgent) },
        { key: 'run-agent', label: 'Run an agent', run: go(ROUTES.runAgent) },
        ...(project ? [{ key: 'copy-prompt', label: 'Copy a prompt for your coding agent', run: () => void copyPrompt() }] : []),
      ],
    },
    { heading: 'Agents', hits: agents.map((agent) => ({ key: agent.id, label: agent.name, detail: agent.description, run: go(agentPath(agent.id)) })) },
    { heading: 'Sessions', hits: sessions.map((session) => ({ key: session.id, label: session.name, run: go(sessionPath(session.id)) })) },
    { heading: 'MCP connections', hits: connections.map((connection) => ({ key: connection.id, label: connection.name, run: go(mcpConnectionPath(connection.id)) })) },
    {
      heading: `Projects in ${organisation?.name ?? 'this organisation'}`,
      hits: projects
        .filter((candidate) => candidate.id !== projectId)
        .map((candidate) => ({
          key: candidate.id,
          label: candidate.name,
          run: () => {
            setCurrentProjectId(candidate.id)
            go(ROUTES.home)()
          },
        })),
    },
    { heading: 'Pages', hits: PAGES.map((page) => ({ key: page.path, label: page.label, run: go(page.path) })) },
    { heading: 'Settings', hits: SETTINGS.map(({ label, to }) => ({ key: to, label, run: go(to) })) },
  ]

  return (
    <>
      <CommandInput placeholder="Find an agent, session, connection or project" value={query} onValueChange={setQuery} />
      <CommandList className="max-h-[380px]">
        <CommandEmpty>Nothing matches.</CommandEmpty>
        {groups
          .filter((group) => group.hits.length > 0)
          .map((group) => (
            <CommandGroup key={group.heading} heading={group.heading}>
              {group.hits.map((hit) => (
                // The id keeps two things with one name apart; cmdk matches on keywords too.
                <CommandItem key={hit.key} value={`${hit.label} ${hit.key}`} keywords={[group.heading]} onSelect={hit.run}>
                  <span className="truncate">{hit.label}</span>
                  {hit.detail && <span className="ml-auto max-w-[45%] truncate text-meta text-fg-muted">{hit.detail}</span>}
                </CommandItem>
              ))}
            </CommandGroup>
          ))}
      </CommandList>
    </>
  )
}
