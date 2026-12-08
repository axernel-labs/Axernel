import { Check, ChevronsUpDown, FolderKanban } from 'lucide-react'
import { Link } from 'react-router-dom'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem, useSidebar } from '@/components/ui/sidebar'
import { useCurrentProject } from '@/contexts/current-project-context'
import { ROUTES } from '@/lib/routes'

export function ProjectSwitcher() {
  const { status, projects, project, select } = useCurrentProject()
  const { isMobile } = useSidebar()
  const label = project?.name ?? 'Choose a project'
  // The row shows the value alone, so the entity is spoken here instead. With
  // nothing selected the label IS the invitation, and naming the entity twice
  // would only pad it.
  const description = project ? `Project: ${project.name}` : label

  return (
    // The switcher scopes everything below it, so it must not read as the
    // first destination. What separates it is the SURFACE, not a caption: it
    // is the only bordered, filled row in the rail, and a bordered row is a
    // field. The entity word is a constant, so it is spent where it informs
    // (the menu, the label, the collapsed tooltip) rather than on a row whose
    // only scarce resource is horizontal text width.
    <SidebarMenu className="mb-2">
      <SidebarMenuItem>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            {/* Collapsed, the field closes to a square around its glyph: the
                width changes, the height and the glyph's x do not. */}
            <SidebarMenuButton
              aria-label={project ? `${description}. Change project` : description}
              tooltip={description}
              className="border-border bg-control h-8 rounded-md border data-[state=open]:bg-sidebar-accent group-data-[collapsible=icon]:w-8! group-data-[collapsible=icon]:px-0! group-data-[collapsible=icon]:justify-center"
            >
              <FolderKanban />
              {/* `rail-x` is a track that closes to zero and clips exactly ONE
                  child, so each thing that vacates carries its own. */}
              <span className="rail-x flex-1 text-left">
                {status === 'loading' ? (
                  <span aria-hidden className="block h-3 w-24 rounded-sm bg-[var(--wash-hover)]" />
                ) : (
                  <span className="block truncate font-medium">{label}</span>
                )}
              </span>
              <span className="rail-x ml-auto">
                <ChevronsUpDown className="size-4 shrink-0 text-fg-2" />
              </span>
            </SidebarMenuButton>
          </DropdownMenuTrigger>
          <DropdownMenuContent className="min-w-56 rounded-lg" side={isMobile ? 'bottom' : 'right'} align="start" sideOffset={4}>
            <DropdownMenuLabel className="text-label text-fg-muted">Projects</DropdownMenuLabel>
            {projects.map((candidate) => (
              <DropdownMenuItem key={candidate.id} onSelect={() => select(candidate.id)}>
                <span className="truncate">{candidate.name}</span>
                {candidate.id === project?.id && <Check className="ml-auto" />}
              </DropdownMenuItem>
            ))}
            {projects.length > 0 && <DropdownMenuSeparator />}
            <DropdownMenuItem asChild>
              <Link to={ROUTES.projects}>Manage projects</Link>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
