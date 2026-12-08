import { Link, useNavigate } from 'react-router-dom'
import { signUp } from '@/api/auth'
import { AuthFrame } from '@/components/auth/auth-frame'
import { GithubSignIn } from '@/components/auth/github-sign-in'
import { SignUpForm } from '@/components/auth/sign-up-form'
import { useAppConfig } from '@/hooks/use-app-config'
import { ROUTES } from '@/lib/routes'

export function SignUpPage() {
  const navigate = useNavigate()
  const config = useAppConfig()

  return (
    <AuthFrame title="Create account">
      {config && !config.signupEnabled && (
        <p className="text-body text-fg-2">
          Sign up is turned off on this platform. Already have an account?{' '}
          <Link to={ROUTES.signIn} className="text-foreground underline">Sign in</Link>
        </p>
      )}
      {config?.signupEnabled && (
        <>
          <GithubSignIn offered={config.githubSignInEnabled} />
          <SignUpForm
            onSubmit={async ({ orgName, name, email, password }) => {
              // The platform also creates a Default project in the new organisation.
              await signUp({ organisationName: orgName, name, email, password })
              navigate(ROUTES.overview, { replace: true })
            }}
          />
        </>
      )}
    </AuthFrame>
  )
}
