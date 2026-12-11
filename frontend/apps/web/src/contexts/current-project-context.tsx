import * as React from 'react'
import { listAllProjects, type Project } from '@/api/projects'
import { getCurrentProjectId, PROJECT_CHANGED, setCurrentProjectId } from '@/api/scope'

interface CurrentProjectValue {
  status: 'loading' | 'ready' | 'error'
  projects: Project[]
  project: Project | null
  select: (id: string) => void
  reload: () => void
}

const CurrentProjectContext = React.createContext<CurrentProjectValue | undefined>(undefined)

/** The current organisation's projects, and the one the project screens are
 *  scoped to. Mounted inside `OrganisationGate`, which remounts it when the
 *  organisation changes, so it always lists the right organisation's. */
export function CurrentProjectProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = React.useState<CurrentProjectValue['status']>('loading')
  const [projects, setProjects] = React.useState<Project[]>([])
  const [selectedId, setSelectedId] = React.useState(getCurrentProjectId)

  const reload = React.useCallback(() => {
    setStatus('loading')
    listAllProjects().then(
      (list) => {
        setProjects(list)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  React.useEffect(reload, [reload])

  React.useEffect(() => {
    const onChange = () => setSelectedId(getCurrentProjectId())
    window.addEventListener(PROJECT_CHANGED, onChange)
    return () => window.removeEventListener(PROJECT_CHANGED, onChange)
  }, [])

  const project = projects.find((candidate) => candidate.id === selectedId) ?? projects[0] ?? null

  // A stored id the list does not hold (another organisation's, or a deleted
  // project) falls back to the first project.
  React.useEffect(() => {
    if (status === 'ready' && project && project.id !== selectedId) setCurrentProjectId(project.id)
  }, [status, project, selectedId])

  // The API layer reads the project from the scope, which the effect above
  // writes after the screens' own effects have run. Until the two agree the
  // list is still loading, or a screen fetches with no project to scope it.
  const settled = !project || project.id === selectedId

  const value = React.useMemo<CurrentProjectValue>(
    () => ({ status: settled ? status : 'loading', projects, project, select: setCurrentProjectId, reload }),
    [status, settled, projects, project, reload],
  )

  return <CurrentProjectContext.Provider value={value}>{children}</CurrentProjectContext.Provider>
}

export function useCurrentProject(): CurrentProjectValue {
  const value = React.useContext(CurrentProjectContext)
  if (!value) throw new Error('useCurrentProject must be used within a CurrentProjectProvider')
  return value
}
