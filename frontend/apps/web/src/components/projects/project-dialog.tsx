import { type FormEvent, useState } from 'react'
import type { Project } from '@/api/projects'
import { FieldError, FieldShell } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Dialog, DialogBody, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'

const NAME_ID = 'project-name'

/** Creates a project, or renames the one given. A name is all a project has. */
export function ProjectDialog({
  open,
  project,
  onOpenChange,
  onSubmit,
}: {
  open: boolean
  project?: Project
  onOpenChange: (open: boolean) => void
  onSubmit: (name: string) => Promise<void>
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="ask">
        {/* Mounted only while open, so every open starts from its own seed. */}
        <ProjectForm project={project} onSubmit={onSubmit} onCancel={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  )
}

function ProjectForm({ project: opened, onSubmit, onCancel }: { project?: Project; onSubmit: (name: string) => Promise<void>; onCancel: () => void }) {
  // The page clears its target the moment the dialog starts to close, so the
  // form keeps the subject it opened on and its title does not flip on the way out.
  const [project] = useState(opened)
  const [name, setName] = useState(project?.name ?? '')
  const [submitting, setSubmitting] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  const title = project ? 'Rename project' : 'New project'

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!name.trim()) {
      setFailure('Enter a name')
      return
    }
    setSubmitting(true)
    try {
      await onSubmit(name.trim())
    } catch (error) {
      setFailure(error instanceof Error ? error.message : 'The project was not saved')
      setSubmitting(false)
    }
  }

  return (
    <form aria-label={title} noValidate className="grid gap-8" onSubmit={(event) => void submit(event)}>
      <DialogHeader>
        <DialogTitle>{title}</DialogTitle>
      </DialogHeader>
      <DialogBody>
        <FieldShell label="Name" htmlFor={NAME_ID} required>
          <Input
            id={NAME_ID}
            value={name}
            placeholder="Release notes"
            autoFocus
            onChange={(event) => {
              setName(event.target.value)
              setFailure(null)
            }}
          />
        </FieldShell>
        <div role="alert" className="min-h-4">
          <FieldError className="mt-0">{failure}</FieldError>
        </div>
      </DialogBody>
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" loading={submitting}>
          {project ? 'Save' : 'Create project'}
        </Button>
      </DialogFooter>
    </form>
  )
}
