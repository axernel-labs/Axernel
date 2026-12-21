import { useState } from 'react'
import { FieldShell } from '@/components/branded'
import { DialogForm } from '@/components/shared/dialog-form'
import { Input } from '@/components/ui/input'

/** A name is all a new project needs. */
export function NewProjectForm({ onSubmit, onCancel }: { onSubmit: (name: string) => Promise<void>; onCancel: () => void }) {
  const [name, setName] = useState('')
  return (
    <DialogForm inline title="New project" submitLabel="Create project" problem={name.trim() ? null : 'Enter a name'} onSubmit={() => onSubmit(name.trim())} onCancel={onCancel}>
      <FieldShell label="Name" htmlFor="new-project-name" required className="max-w-[460px]">
        <Input id="new-project-name" value={name} placeholder="Release notes" autoFocus onChange={(event) => setName(event.target.value)} />
      </FieldShell>
    </DialogForm>
  )
}
