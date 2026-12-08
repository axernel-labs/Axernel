import { useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { resumeAccount } from '@/api/auth'
import { ROUTES } from '@/lib/routes'

/** Where GitHub sign-in returns to. The browser holds the cookies, but this
 *  app never saw who signed in, so it asks, then goes on into the console, or
 *  back to sign in when nobody is there. */
export function AuthCallbackPage() {
  const navigate = useNavigate()

  useEffect(() => {
    let current = true
    void resumeAccount().then((account) => {
      if (current) navigate(account ? ROUTES.overview : ROUTES.signIn, { replace: true })
    })
    return () => {
      current = false
    }
  }, [navigate])

  return null
}
