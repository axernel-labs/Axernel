import { useSearchParams } from 'react-router-dom'
import { AuthFrame } from '@/components/auth/auth-frame'

type ConsentResult = 'granted' | 'failed' | 'unavailable'

const OUTCOMES: Record<ConsentResult, { title: string; body: string }> = {
  granted: {
    title: 'Access granted',
    body: 'Return to Axernel and choose Verify on the authorization to finish connecting. You can close this tab.',
  },
  failed: {
    title: 'Access not granted',
    body: 'The provider declined or the consent did not finish. This consent link cannot be used again. Choose Connect on the authorization in Axernel for a new link.',
  },
  unavailable: {
    title: 'Could not finish connecting',
    body: 'Axernel could not reach its MCP gateway. Open the consent page again from Axernel in a moment, or choose Connect for a new link.',
  },
}

/** Where the MCP OAuth callback lands. It reports the outcome; Verify in the console confirms it with the gateway. */
export function MCPConsentPage() {
  const [params] = useSearchParams()
  const result = params.get('result')
  const outcome = OUTCOMES[result === 'granted' || result === 'unavailable' ? result : 'failed']
  return (
    <AuthFrame title={outcome.title}>
      <p className="text-body text-fg-2">{outcome.body}</p>
    </AuthFrame>
  )
}
