import { useConfirm } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/use-toast'

/**
 * Cancel for a run in flight. The platform accepts the request before the
 * run has stopped, so once asked the button says so and waits for the run's
 * own phase to end it. `onCancel` returns a message when the platform
 * refused, which the dialog shows without closing.
 */
export function CancelRunAction({ requested, onCancel }: { requested: boolean; onCancel: () => Promise<string | null> }) {
  const confirm = useConfirm()

  async function handleCancel() {
    const cancelled = await confirm({
      title: 'Cancel this run?',
      description: 'The agent is stopped where it is. Whatever it has not published yet is lost. The session stays open for the next run.',
      confirmLabel: 'Cancel run',
      cancelLabel: 'Keep running',
      variant: 'destructive',
      onConfirm: onCancel,
    })
    if (cancelled) toast({ title: 'Cancelling the run', variant: 'success' })
  }

  return (
    <Button type="button" variant="outline" size="sm" loading={requested} loadingText="Cancelling" onClick={() => void handleCancel()}>
      Cancel run
    </Button>
  )
}
