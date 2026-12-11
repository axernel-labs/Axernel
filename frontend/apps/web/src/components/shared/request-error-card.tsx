import { useState, type ReactNode } from 'react'
import { Panel } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { copyText } from '@/lib/clipboard'

const COPIED_TIMEOUT_MS = 1_500

/**
 * The platform rejected the call itself, not the content, so nothing here
 * belongs under a field.
 *
 * A `Panel` framed invalid rather than `FailureCard`: that card's first slot
 * is the name of the resource that failed and its badge is a build or run
 * stage, and a rejected request has neither.
 */
export function RequestErrorCard({
  message,
  requestId,
  action,
}: {
  message: string
  requestId?: string
  action?: ReactNode
}) {
  const [copied, setCopied] = useState(false)

  async function onCopy() {
    if (!requestId) return
    await copyText(requestId)
    setCopied(true)
    window.setTimeout(() => setCopied(false), COPIED_TIMEOUT_MS)
  }

  return (
    <Panel title="Request error" invalid>
      <p className="text-body text-danger">{message}</p>
      {(action || requestId) && (
        <div className="mt-3 flex items-center gap-2.5">
          {action}
          {requestId && (
            <>
              <Button type="button" variant="ghost" size="sm" onClick={() => void onCopy()}>
                {copied ? 'Copied' : 'Copy request id'}
              </Button>
              <span className="text-label text-fg-muted">{`request id ${requestId}`}</span>
            </>
          )}
        </div>
      )}
    </Panel>
  )
}
