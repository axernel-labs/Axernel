import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { createProject, updateProject, type Project } from '@/api/projects'
import { PageHeader } from '@/components/branded'
import { ProjectDialog } from '@/components/projects/project-dialog'
import { ProjectList } from '@/components/projects/project-list'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'
import { useCurrentProject } from '@/contexts/current-project-context'
import { projectMembersPath } from '@/lib/routes'

// `null` is closed, `'new'` is creating, a project is renaming that one.
type DialogTarget = null | 'new' | Project

/** `/projects`: the organisation's projects, read from the same list the
 *  switcher holds, so a new or renamed project shows there at once. */
export function ProjectsPage() {
  const navigate = useNavigate()
  const { status, projects, project, select, reload } = useCurrentProject()
  const [target, setTarget] = useState<DialogTarget>(null)

  async function submit(name: string) {
    if (target === 'new') {
      const created = await createProject({ name })
      toast({ title: `Project ${created.name} created`, variant: 'success' })
      reload()
      select(created.id)
    } else if (target) {
      const renamed = await updateProject(target.id, { name })
      toast({ title: `Renamed to ${renamed.name}`, variant: 'success' })
      reload()
    }
    setTarget(null)
  }

  return (
    <>
      <PageHeader actions={<Button onClick={() => setTarget('new')}>New project</Button>} />
      <ProjectList
        status={status}
        projects={projects}
        currentId={project?.id ?? null}
        onOpen={(opened) => navigate(projectMembersPath(opened.id))}
        onSelect={select}
        onRename={setTarget}
        onCreate={() => setTarget('new')}
        onReload={reload}
      />
      <ProjectDialog open={target !== null} project={target !== null && target !== 'new' ? target : undefined} onOpenChange={(open) => !open && setTarget(null)} onSubmit={submit} />
    </>
  )
}
