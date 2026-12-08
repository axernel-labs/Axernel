import { useEffect, useState } from 'react'
import { getAppConfig, type AppConfig } from '@/api/config'

/** The platform's config, or null until it is known. A failed read hides
 *  GitHub and keeps sign-up: the platform refuses a sign-up it has turned off. */
export function useAppConfig(): AppConfig | null {
  const [config, setConfig] = useState<AppConfig | null>(null)

  useEffect(() => {
    let current = true
    void getAppConfig()
      .catch((): AppConfig => ({ githubSignInEnabled: false, signupEnabled: true }))
      .then((next) => {
        if (current) setConfig(next)
      })
    return () => {
      current = false
    }
  }, [])

  return config
}
