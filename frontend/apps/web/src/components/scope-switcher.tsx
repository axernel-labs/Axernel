import { useEffect, useState } from 'react'
import { ChevronsUpDown, FolderKanban } from 'lucide-react'
import { useLocation, useNavigate } from 'react-router-dom'
import { OrganisationRole } from '@/api/contract'
import { createProject, listAllProjects, type Project } from '@/api/projects'
import { setCurrentOrganisationId, setCurrentProjectId } from '@/api/scope'
import { ORGANISATION_ROLE_LABELS } from '@/calc/member-roles'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { useSidebar } from '@/components/ui/sidebar'
import { toast } from '@/components/ui/use-toast'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { useCurrentProject } from '@/contexts/current-project-context'
import { cn } from '@/lib/utils'
import { organisationSettingsPath, ROUTES } from '@/lib/routes'

const OPTION = 'focus-ring-inset flex w-full items-baseline justify-between gap-3 rounded-[7px] px-3 py-2 text-left text-body font-medium hover:bg-[var(--wash-hover)]'

/** What every screen is scoped to, and the one place to change it: pick an
 *  organisation on the left, then one of its projects. */
export function ScopeSwitcher() {
  const { organisation } = useCurrentOrganisation()
  const { project } = useCurrentProject()
  const { isMobile } = useSidebar()
  const [open, setOpen] = useState(false)

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <button
          type="button"
          aria-label={`Organisation ${organisation?.name ?? 'none'}, project ${project?.name ?? 'none'}. Switch`}
          className="focus-ring-edge flex h-[54px] w-full flex-none items-center overflow-hidden rounded-[10px] border border-border-strong bg-card px-2.5 text-left hover:bg-secondary group-data-[collapsible=icon]:size-8 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:px-0"
        >
          <FolderKanban aria-hidden className="hidden size-4 flex-none text-fg-2 group-data-[collapsible=icon]:block" />
          <span className="min-w-0 flex-1 group-data-[collapsible=icon]:hidden">
            <span className="block truncate text-label text-fg-muted">{organisation?.name}</span>
            <span className="block truncate text-body font-semibold">{project?.name ?? 'Choose a project'}</span>
          </span>
          <ChevronsUpDown aria-hidden className="size-4 flex-none text-fg-muted group-data-[collapsible=icon]:hidden" />
        </button>
      </PopoverTrigger>
      <PopoverContent
        align="start"
        side={isMobile ? 'bottom' : 'right'}
        sideOffset={8}
        aria-label="Switch organisation or project"
        className="grid w-[600px] max-w-[calc(100vw-24px)] grid-cols-[2fr_3fr] overflow-hidden p-0"
      >
        <SwitcherPanel onDone={() => setOpen(false)} />
      </PopoverContent>
    </Popover>
  )
}

type Listed = { status: 'loading' } | { status: 'error' } | { status: 'ready'; projects: Project[] }

/** Mounted each time the switcher opens, so its search and the organisation
 *  it shows start over. */
function SwitcherPanel({ onDone }: { onDone: () => void }) {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const { organisations, organisation } = useCurrentOrganisation()
  const { project, reload } = useCurrentProject()
  const [shown, setShown] = useState(organisation!)
  const [listed, setListed] = useState<Listed>({ status: 'loading' })
  const [query, setQuery] = useState('')
  const [creating, setCreating] = useState(false)

  useEffect(() => {
    let cancelled = false
    setListed({ status: 'loading' })
    listAllProjects(shown.id).then(
      (projects) => {
        if (!cancelled) setListed({ status: 'ready', projects })
      },
      () => {
        if (!cancelled) setListed({ status: 'error' })
      },
    )
    return () => {
      cancelled = true
    }
  }, [shown.id])

  const name = query.trim()
  const projects = listed.status === 'ready' ? listed.projects : []
  const found = projects.filter((candidate) => candidate.name.toLowerCase().includes(name.toLowerCase()))
  const admin = shown.role === OrganisationRole.ORGANISATION_ROLE_ADMIN
  const canCreate =
    listed.status === 'ready' &&
    admin &&
    name !== '' &&
    !projects.some((candidate) => candidate.name.toLowerCase() === name.toLowerCase())

  function open(projectId: string) {
    setCurrentOrganisationId(shown.id)
    setCurrentProjectId(projectId)
    // An agent or session on screen belongs to the project being left, so
    // land on the section it was in.
    navigate(`/${pathname.split('/')[1]}`)
    onDone()
  }

  // An organisation is otherwise entered by opening one of its projects;
  // its settings page is for admins.
  function openSettings() {
    setCurrentOrganisationId(shown.id)
    navigate(organisationSettingsPath('projects'))
    onDone()
  }

  async function create() {
    setCreating(true)
    try {
      const created = await createProject({ name }, shown.id)
      toast({ title: `Project ${created.name} created`, variant: 'success' })
      if (shown.id === organisation!.id) reload()
      open(created.id)
    } catch (error) {
      toast({ title: (error as Error).message, variant: 'destructive' })
      setCreating(false)
    }
  }

  return (
    <>
      <div className="border-r border-border-subtle bg-secondary p-2">
        <p className="px-3 pb-1 pt-1.5 text-label font-medium text-fg-muted">Organisations</p>
        {organisations.map((candidate) => (
          <button
            key={candidate.id}
            type="button"
            aria-pressed={candidate.id === shown.id}
            onClick={() => setShown(candidate)}
            className={cn(OPTION, candidate.id === shown.id && 'bg-[var(--wash-selected)]')}
          >
            <span className="min-w-0">
              <span className="block truncate">{candidate.name}</span>
              <span className="block text-meta font-normal text-fg-muted">{ORGANISATION_ROLE_LABELS[candidate.role]}</span>
            </span>
          </button>
        ))}
      </div>
      <div className="min-w-0 p-2">
        <Input autoFocus aria-label="Find a project" placeholder={`Find a project in ${shown.name}`} value={query} onChange={(event) => setQuery(event.target.value)} />
        <div className="mt-1.5 max-h-[260px] overflow-auto">
          {found.map((candidate) => (
            <button key={candidate.id} type="button" onClick={() => open(candidate.id)} className={OPTION}>
              <span className="min-w-0 truncate">{candidate.name}</span>
              {candidate.id === project?.id && <span className="flex-none text-meta font-normal text-fg-muted">Current</span>}
            </button>
          ))}
        </div>
        <p role="status" className="px-3 py-1.5 text-meta text-fg-muted">
          {listed.status === 'loading' && 'Loading projects'}
          {listed.status === 'error' && 'Couldn’t load projects. Close and reopen the project list to retry.'}
          {listed.status === 'ready' && (found.length ? `${found.length} ${found.length === 1 ? 'project' : 'projects'}` : name ? 'No project with that name.' : admin ? 'No projects yet. Type a name to create one.' : 'No projects you can open. Ask an organisation admin to add you to one.')}
        </p>
        {project && (
          <button
            type="button"
            className={cn(OPTION, 'text-meta font-normal text-fg-muted')}
            onClick={() => {
              navigate(ROUTES.projectSettings)
              onDone()
            }}
          >
            <span className="truncate">Settings for {project.name}</span>
          </button>
        )}
        {admin && listed.status === 'ready' && projects.length === 0 && shown.id !== organisation!.id && (
          <button type="button" className={cn(OPTION, 'text-meta font-normal text-fg-muted')} onClick={openSettings}>
            <span className="truncate">Settings for {shown.name}</span>
          </button>
        )}
        {canCreate && (
          <Button variant="outline" className="mt-1 w-full" disabled={creating} onClick={() => void create()}>
            <span className="truncate">Create project "{name}"</span>
          </Button>
        )}
      </div>
    </>
  )
}
