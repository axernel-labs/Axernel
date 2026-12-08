import { Building2, Check, ChevronsUpDown } from 'lucide-react'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem, useSidebar } from '@/components/ui/sidebar'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'

/** Same field as `ProjectSwitcher`, one scope up: the organisation every
 *  screen below it belongs to. */
export function OrganisationSwitcher() {
  const { status, organisations, organisation, select } = useCurrentOrganisation()
  const { isMobile } = useSidebar()
  // In the app `OrganisationGate` renders the shell only once there is one;
  // a story may render it while the list loads.
  const label = organisation?.name ?? 'Organisation'
  const description = `Organisation: ${label}`

  return (
    <SidebarMenu className="mb-1">
      <SidebarMenuItem>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <SidebarMenuButton
              aria-label={`${description}. Change organisation`}
              tooltip={description}
              className="border-border bg-control h-8 rounded-md border data-[state=open]:bg-sidebar-accent group-data-[collapsible=icon]:w-8! group-data-[collapsible=icon]:px-0! group-data-[collapsible=icon]:justify-center"
            >
              <Building2 />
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
            <DropdownMenuLabel className="text-label text-fg-muted">Organisations</DropdownMenuLabel>
            {organisations.map((candidate) => (
              <DropdownMenuItem key={candidate.id} onSelect={() => select(candidate.id)}>
                <span className="truncate">{candidate.name}</span>
                {candidate.id === organisation?.id && <Check className="ml-auto" />}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
