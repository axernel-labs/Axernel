import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { createProject, type Project } from '@/api/projects'
import { SectionHeader } from '@/components/branded'
import { NewProjectForm } from '@/components/projects/new-project-form'
import { ProjectList } from '@/components/projects/project-list'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useCurrentProject } from '@/contexts/current-project-context'
import { projectSettingsPath, ROUTES } from '@/lib/routes'

/** The organisation's projects, read from the same list the switcher holds, so
 *  a new one shows there at once. */
export function ProjectsTab() {
  const navigate = useNavigate()
  const { status, projects, project, select, reload } = useCurrentProject()
  const [creating, setCreating] = useState(false)

  async function create(name: string) {
    const created = await createProject({ name })
    toast({ title: `Project ${created.name} created`, variant: 'success' })
    setCreating(false)
    reload()
    select(created.id)
  }

  function go(opened: Project, path: string) {
    select(opened.id)
    navigate(path)
  }

  return (
    <>
      <SectionHeader
        title="Projects"
        hint="Each has its own agents, sessions, environments, secrets and files."
        actions={
          <Button aria-expanded={creating} onClick={() => setCreating(!creating)}>
            New project
          </Button>
        }
      />
      {creating && <NewProjectForm onSubmit={create} onCancel={() => setCreating(false)} />}
      <ProjectList
        status={status}
        projects={projects}
        currentId={project?.id ?? null}
        onOpen={(opened) => go(opened, ROUTES.home)}
        onSettings={(opened) => go(opened, projectSettingsPath('members'))}
        onCreate={() => setCreating(true)}
        onReload={reload}
      />
    </>
  )
}
