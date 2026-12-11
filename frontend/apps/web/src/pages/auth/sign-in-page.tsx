import { useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { githubSignInError, signIn } from '@/api/auth'
import { AuthFrame } from '@/components/auth/auth-frame'
import { GithubSignIn } from '@/components/auth/github-sign-in'
import { SignInForm } from '@/components/auth/sign-in-form'
import { AlertBanner } from '@/components/branded'
import { useAppConfig } from '@/hooks/use-app-config'
import { ROUTES } from '@/lib/routes'

export function SignInPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const [params] = useSearchParams()
  const state = location.state as { from?: string; notice?: string } | null
  const from = state?.from ?? ROUTES.overview
  const config = useAppConfig()
  // A failed GitHub sign-in lands here with the platform's reason.
  const githubError = params.get('auth_error')

  return (
    <AuthFrame title="Sign in">
      {/* A screen that signed the person out on purpose, such as a password change, says why. */}
      {state?.notice && <AlertBanner tone="info">{state.notice}</AlertBanner>}
      {githubError && <AlertBanner tone="danger">{githubSignInError(githubError)}</AlertBanner>}
      <GithubSignIn offered={config?.githubSignInEnabled ?? false} returnTo={from === ROUTES.cliApprove ? ROUTES.cliAuthCallback : ROUTES.authCallback} />
      <SignInForm
        returnTo={from}
        signupOffered={config?.signupEnabled ?? false}
        onSubmit={async (draft) => {
          await signIn(draft)
          navigate(from, { replace: true })
        }}
      />
    </AuthFrame>
  )
}
