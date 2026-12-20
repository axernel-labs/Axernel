import { useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'
import { AuthFrame } from '@/components/auth/auth-frame'
import { announceConsentGranted } from '@/lib/mcp-consent-events'

type ConsentResult = 'granted' | 'failed' | 'unavailable'

const OUTCOMES: Record<ConsentResult, { title: string; body: string }> = {
  granted: {
    title: 'Access granted',
    body: 'You can close this tab. Axernel is checking the connection. If it still says Awaiting consent, choose Verify there.',
  },
  failed: {
    title: 'Access not granted',
    body: 'The provider declined or the consent did not finish. This consent link cannot be used again. Choose Sign in on the authorization in Axernel for a new link.',
  },
  unavailable: {
    title: 'Could not finish connecting',
    body: 'Axernel could not reach its MCP gateway. Open the consent page again from Axernel in a moment, or choose Sign in for a new link.',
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
