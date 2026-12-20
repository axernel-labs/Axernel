import { useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'
import { AuthFrame } from '@/components/auth/auth-frame'
import { announceConsentGranted } from '@/lib/mcp-consent-events'

type ConsentResult = 'granted' | 'failed' | 'unavailable'

const OUTCOMES: Record<ConsentResult, { title: string; body: string }> = {
  granted: {
    title: 'Access granted',
    body: 'Close this tab and return to the MCP connection in Axernel. If the authorization still says “Awaiting consent”, select Verify.',
  },
  failed: {
    title: 'Access not granted',
    body: 'Return to the MCP connection in Axernel and select Sign in to get a new link.',
  },
  unavailable: {
    title: 'Could not finish connecting',
    body: 'Axernel couldn’t reach the MCP gateway. Wait a moment, then select Sign in on the connection to try again.',
  },
}

/** Where the MCP OAuth callback lands. It reports the outcome, and the tab that asked confirms a granted one with the gateway. */
export function MCPConsentPage() {
  const [params] = useSearchParams()
  const result = params.get('result')
  const outcome = OUTCOMES[result === 'granted' || result === 'unavailable' ? result : 'failed']

  useEffect(() => {
    if (result === 'granted') announceConsentGranted()
  }, [result])

  return (
    <AuthFrame title={outcome.title}>
      <p className="text-body text-fg-2">{outcome.body}</p>
    </AuthFrame>
  )
}
