import { useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import { updateProject } from '@/api/projects'
import { SDK_DEFAULT_PROJECT } from '@/calc/agent-code'
import { wholeNumber } from '@/calc/form-rules'
import { AlertBanner, FieldShell, PageHeader } from '@/components/branded'
import { CopyWell } from '@/components/shared/copy-well'
import { SplitSection } from '@/components/split-screen'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { toast } from '@/components/ui/use-toast'
import { useCurrentOrganisation } from '@/contexts/current-organisation-context'
import { useCurrentProject } from '@/contexts/current-project-context'
import type { ProjectSettingsTab } from '@/lib/routes'
import { ProjectMembersTab } from './project-members-tab'

const TABS: { value: ProjectSettingsTab; label: string }[] = [
  { value: 'members', label: 'Members' },
  { value: 'general', label: 'General' },
]

/** `/project-settings`: who works in the current project, its name and its id. */
export function ProjectSettingsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const { project } = useCurrentProject()
  const { organisation } = useCurrentOrganisation()
  const tab = TABS.find(({ value }) => value === searchParams.get('tab'))?.value ?? 'members'

  return (
    <Tabs value={tab} onValueChange={(next) => setSearchParams({ tab: next }, { replace: true })} className="gap-0">
      <PageHeader title="Project settings" subtitle={`${organisation!.name} / ${project!.name}`} />
      <TabsList className="mb-7 self-start">
        {TABS.map(({ value, label }) => (
          <TabsTrigger key={value} value={value}>
            {label}
          </TabsTrigger>
        ))}
      </TabsList>
      <TabsContent value="members">
        <ProjectMembersTab />
      </TabsContent>
      <TabsContent value="general">
        <GeneralTab />
      </TabsContent>
    </Tabs>
  )
}

function GeneralTab() {
  const { project: current, reload } = useCurrentProject()
  const project = current!
  const [name, setName] = useState(project.name)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string>()
  const renamed = name.trim()

  async function rename(event: FormEvent) {
    event.preventDefault()
    setSaving(true)
    setError(undefined)
    try {
      const saved = await updateProject(project.id, { name: renamed })
      toast({ title: `Renamed to ${saved.name}`, variant: 'success' })
      reload()
    } catch (refusal) {
      setError((refusal as Error).message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div>
      <SplitSection title="Name" hint="Shown in the project switcher.">
        <form onSubmit={(event) => void rename(event)} className="max-w-[520px]">
          <FieldShell label="Project name" htmlFor="project-name" required error={error}>
            <div className="flex gap-2">
              <Input id="project-name" value={name} onChange={(event) => setName(event.target.value)} disabled={saving} />
              <Button type="submit" size="lg" loading={saving} disabled={renamed === '' || renamed === project.name}>
                Save
              </Button>
            </div>
          </FieldShell>
        </form>
        {project.name === SDK_DEFAULT_PROJECT && (
          <AlertBanner tone="info">
            The Go SDK looks for a project named <code>Default</code>. If you rename it, update code that calls <code>Projects.Default</code> to use <code>Projects.Find</code> with the new name.
          </AlertBanner>
        )}
      </SplitSection>
      <CheckpointRetentionSection />
      <SplitSection title="Project ID" hint="For the API and the CLI.">
        <CopyWell value={project.id} label="project ID" className="max-w-[520px]" />
      </SplitSection>
    </div>
  )
}

function CheckpointRetentionSection() {
  const { project: current, reload } = useCurrentProject()
  const project = current!
  const [text, setText] = useState(String(project.checkpointRetentionCount))
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string>()
  const count = wholeNumber(text, 0)
  const invalid = count === null || Number.isNaN(count)

  async function save(event: FormEvent) {
    event.preventDefault()
    if (invalid) return
    setSaving(true)
    setError(undefined)
    try {
      await updateProject(project.id, { checkpointRetentionCount: count })
      toast({ title: 'Checkpoint setting saved', variant: 'success' })
      reload()
    } catch (refusal) {
      setError((refusal as Error).message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <SplitSection title="Checkpoints" hint="Saved workspaces, used to continue a session in a new sandbox.">
      <form onSubmit={(event) => void save(event)} className="max-w-[520px]">
        <FieldShell
          label="Checkpoints to keep per session"
          htmlFor="checkpoint-retention"
          required
          hint="Older ones are permanently deleted. Enter 0 to keep all."
          error={invalid ? 'Enter a whole number, 0 or more' : error}
        >
          <div className="flex gap-2">
            <Input id="checkpoint-retention" inputMode="numeric" value={text} onChange={(event) => setText(event.target.value)} disabled={saving} />
            <Button type="submit" size="lg" loading={saving} disabled={invalid || count === project.checkpointRetentionCount}>
              Save
            </Button>
          </div>
        </FieldShell>
      </form>
    </SplitSection>
  )
}
