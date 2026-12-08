import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'

/** One entry of a list the agent references: a grey well holding its fields,
 *  with Remove at its foot. */
export function ListEditorRow({ children, onRemove, removeLabel, disabled }: { children: ReactNode; onRemove: () => void; removeLabel: string; disabled?: boolean }) {
  return (
    <div className="flex w-full flex-col gap-3 rounded-lg bg-[var(--well)] p-3.5">
      <div className="grid grid-cols-2 gap-x-4 gap-y-3">{children}</div>
      <Button type="button" variant="ghost" size="sm" className="self-end" onClick={onRemove} disabled={disabled} aria-label={removeLabel}>
        Remove
      </Button>
    </div>
  )
}

/**
 * The rows, then the control that adds one under them. When the organisation
 * or project has nothing to pick yet, the add becomes a way to go and make one
 * instead of a control that can only produce an empty row.
 */
export function ListEditor({
  children,
  addLabel,
  onAdd,
  available,
  missing,
  disabled,
}: {
  children: ReactNode
  addLabel: string
  onAdd: () => void
  /** Whether there is anything to pick. */
  available: boolean
  /** What to say, and where to go, when there is not. */
  missing: { text: string; to: string; linkLabel: string }
  disabled?: boolean
}) {
  return (
    <div className="flex flex-col items-start gap-3">
      {children}
      {available ? (
        <Button type="button" variant="outline" size="sm" onClick={onAdd} disabled={disabled}>
          <Plus />
          {addLabel}
        </Button>
      ) : (
        <p className="text-meta text-fg-muted">
          {`${missing.text} `}
          <Link to={missing.to} className="text-fg-2 underline decoration-border-strong underline-offset-4 hover:text-foreground">
            {missing.linkLabel}
          </Link>
        </p>
      )}
    </div>
  )
}
