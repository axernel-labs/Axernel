import type { ComponentProps, MouseEvent } from 'react'
import { renewLogin } from '@/api/auth'

/**
 * A link that downloads from the platform. The browser follows a plain link
 * with whatever access cookie it holds and cannot renew one that expired, so
 * a click renews the login first and then follows the link, keeping its
 * `download` file name. A login that cannot be renewed signs the person out
 * instead of saving an error page.
 */
export function DownloadLink({ onClick, ...anchor }: ComponentProps<'a'> & { href: string }) {
  async function follow(event: MouseEvent<HTMLAnchorElement>) {
    onClick?.(event)
    if (event.defaultPrevented) return
    event.preventDefault()
    try {
      await renewLogin()
    } catch {
      return
    }
    const link = document.createElement('a')
    link.href = anchor.href
    if (anchor.download) link.download = typeof anchor.download === 'string' ? anchor.download : ''
    link.click()
  }

  return <a {...anchor} onClick={(event) => void follow(event)} />
}
