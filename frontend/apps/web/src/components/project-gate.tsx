import { Fragment, type ReactNode } from 'react'
import { Navigate } from 'react-router-dom'
import { EmptyState, NoConnectionGlyph } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { useCurrentProject } from '@/contexts/current-project-context'
import { organisationSettingsPath } from '@/lib/routes'

/** Keeps a project's screens off the page until there is a project to scope
 *  them to. Keyed on the project, so switching it remounts what is inside and
 *  nothing keeps showing the previous project's rows. */
export function ProjectGate({ children }: { children: ReactNode }) {
  const { status, project, reload } = useCurrentProject()
  if (status === 'loading') return null
  if (status === 'error') {
    return (
      <EmptyState
        icon={<NoConnectionGlyph />}
        className="gap-6"
        title="Projects did not load"
        description="The platform did not answer. Try again in a moment."
        action={<Button onClick={reload}>Try again</Button>}
      />
    )
  }
  if (!project) return <Navigate to={organisationSettingsPath('projects')} replace />
  return <Fragment key={project.id}>{children}</Fragment>
}
