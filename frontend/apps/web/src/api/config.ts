import { platformFetch } from './client'
import type { components } from './contract'

export type AppConfig = components['schemas']['AppConfig']

let appConfig: Promise<AppConfig> | undefined

/** What this platform offers, read once per page load. A failed read is
 *  forgotten so the next caller asks again. */
export function getAppConfig(): Promise<AppConfig> {
  appConfig ??= platformFetch<AppConfig>('/api/v1/config', { skipRefresh: true }).catch((error: unknown) => {
    appConfig = undefined
    throw error
  })
  return appConfig
}
