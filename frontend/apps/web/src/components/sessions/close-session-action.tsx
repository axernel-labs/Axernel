import { MoreVertical } from 'lucide-react'
import { useConfirm } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { toast } from '@/components/ui/use-toast'

/**
 * The header kebab: Close is its only item. It sits behind the kebab rather
 * than as a visible button, and the confirm says what closing ends and what
 * it keeps. `blockedReason` disables it and says why: the platform refuses a
 * close while a run is working. `onClose` returns a message when the
 * platform refused anyway, which the dialog shows without closing.
 */
export function CloseSessionAction({ onClose, blockedReason }: { onClose: () => Promise<string | null>; blockedReason?: string }) {
  const confirm = useConfirm()

  async function handleClose() {
    const closed = await confirm({
      title: 'Close this session?',
      description: 'No further runs can be sent and the sandbox is deleted, with its live activity. The runs, their outputs and artifacts stay readable. A closed session cannot be reopened.',
      confirmLabel: 'Close session',
      variant: 'destructive',
      onConfirm: onClose,
    })
    if (closed) toast({ title: 'Session closed', variant: 'success' })
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button type="button" variant="ghost" size="icon-sm" aria-label="Session actions">
          <MoreVertical />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem disabled={Boolean(blockedReason)} reason={blockedReason} onClick={() => void handleClose()}>
          Close session
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
