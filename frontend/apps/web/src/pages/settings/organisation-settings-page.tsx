import { useSearchParams } from 'react-router-dom'
import { PageHeader } from '@/components/branded'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import type { OrganisationSettingsTab } from '@/lib/routes'
import { ComputeTab } from './compute-tab'
import { ModelsTab } from './models-tab'
import { OrganisationMembersTab } from './organisation-members-tab'
import { ProjectsTab } from './projects-tab'

const TABS: { value: OrganisationSettingsTab; label: string; Body: () => React.ReactNode }[] = [
  { value: 'projects', label: 'Projects', Body: ProjectsTab },
  { value: 'models', label: 'Model providers', Body: ModelsTab },
  { value: 'compute', label: 'Compute', Body: ComputeTab },
  { value: 'members', label: 'Members', Body: OrganisationMembersTab },
]

/** `/organisation-settings`: what every project in the organisation shares. */
export function OrganisationSettingsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { organisation } = useCurrentOrganisation()
  const tab = TABS.find(({ value }) => value === searchParams.get('tab'))?.value ?? 'projects'

  return (
    <Tabs value={tab} onValueChange={(next) => setSearchParams({ tab: next }, { replace: true })} className="gap-0">
      <PageHeader title="Organisation settings" subtitle={`Shared by every project in ${organisation!.name}.`} />
      <TabsList className="mb-7 self-start">
        {TABS.map(({ value, label }) => (
          <TabsTrigger key={value} value={value}>
            {label}
          </TabsTrigger>
        ))}
      </TabsList>
      {TABS.map(({ value, Body }) => (
        <TabsContent key={value} value={value}>
          <Body />
        </TabsContent>
      ))}
    </Tabs>
  )
}
