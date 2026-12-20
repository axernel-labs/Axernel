import { useRef, useState, type FormEvent, type ReactNode } from 'react'
import { FieldError } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { DialogBody, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'

/**
 * The inside of a form dialog: title, fields, the error slot and the two
 * footer buttons. A refusal stays in the dialog beside the button that
 * produced it, with everything typed kept.
 *
 * Render it from a component mounted inside `DialogContent`, so each open
 * starts from its own draft.
 */
export function DialogForm({
  title,
  description,
  submitLabel,
  problem,
  onSubmit,
  onCancel,
  inline = false,
  children,
}: {
  title: string
  description?: ReactNode
  submitLabel: string
  /** What still stops the submit, checked when it is pressed. */
  problem: string | null
  onSubmit: () => Promise<void>
  onCancel: () => void
  /** Draws the form as a card in the page, above the list it adds to. */
  inline?: boolean
  children: ReactNode
}) {
  const [failure, setFailure] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  // A second Enter can land before the disabled button renders; this blocks it at once.
  const inFlight = useRef(false)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (inFlight.current) return
    if (problem) {
      setFailure(problem)
      return
    }
    setFailure(null)
    inFlight.current = true
    setSubmitting(true)
    try {
      await onSubmit()
    } catch (error) {
      setFailure(error instanceof Error ? error.message : 'The platform refused the request')
    } finally {
      inFlight.current = false
      setSubmitting(false)
    }
  }

  if (inline) {
    return (
      <form aria-label={title} noValidate className="mb-6 flex flex-col gap-5 rounded-lg border border-border bg-card p-5" onSubmit={(event) => void submit(event)}>
        <div>
          <h2 className="text-title font-semibold">{title}</h2>
          {description && <p className="mt-0.5 text-meta text-fg-muted">{description}</p>}
        </div>
        {children}
        <div role="alert" className="empty:hidden">
          {failure && <FieldError className="mt-0">{failure}</FieldError>}
        </div>
        <div className="flex gap-2">
          <Button type="submit" loading={submitting}>
            {submitLabel}
          </Button>
          <Button type="button" variant="outline" onClick={onCancel}>
            Cancel
          </Button>
        </div>
      </form>
    )
  }

  return (
    <form aria-label={title} noValidate className="grid gap-8" onSubmit={(event) => void submit(event)}>
      <DialogHeader>
        <DialogTitle>{title}</DialogTitle>
        {description && <DialogDescription>{description}</DialogDescription>}
      </DialogHeader>
      <DialogBody>
        {/* A long form outgrows a short window, so the fields scroll and the
            error and the actions stay in reach. The inset keeps focus rings
            unclipped. */}
        <div className="-mx-1 flex max-h-[calc(100dvh-280px)] flex-col gap-5 overflow-y-auto px-1 pb-1">{children}</div>
        <div role="alert" className="min-h-4">
          <FieldError className="mt-0">{failure}</FieldError>
        </div>
      </DialogBody>
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" loading={submitting}>
          {submitLabel}
        </Button>
      </DialogFooter>
    </form>
  )
}

/** A group of fields inside a dialog: a `name/500` heading 8 above its
 *  fields, separated from the next group by space alone (§11). */
export function DialogGroup({ label, description, children }: { label: string; description?: ReactNode; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-2 pt-3">
      <div>
        <h3 className="text-name font-medium text-foreground">{label}</h3>
        {description && <p className="text-meta text-fg-muted">{description}</p>}
      </div>
      <div className="flex flex-col gap-4">{children}</div>
    </section>
  )
}
