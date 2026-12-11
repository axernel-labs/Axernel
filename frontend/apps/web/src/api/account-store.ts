import { ACCOUNT_CHANGED, SESSION_EXPIRED } from '@/lib/auth-events'
import type { Account } from './mappers/user'

export type { Account }

// The login session itself lives in HttpOnly cookies this code cannot read,
// shared by every tab. What is stored here is only who signed in, so the shell
// can render a name and the gate can decide without a round trip. It grants
// nothing: a stored account whose cookies are gone is found out by the first
// request it makes.
const CURRENT_ACCOUNT_KEY = 'axernel.currentAccount'

function notifyAccountChanged() {
  window.dispatchEvent(new Event(ACCOUNT_CHANGED))
}

function readStoredAccount(): Account | null {
  try {
    const stored = JSON.parse(localStorage.getItem(CURRENT_ACCOUNT_KEY) ?? 'null') as Partial<Account> | null
    return stored?.id && stored.email ? (stored as Account) : null
  } catch {
    return null
  }
}

let currentAccount = readStoredAccount()

export function getCurrentAccount(): Account | null {
  return currentAccount
}

export function setCurrentAccount(account: Account): void {
  currentAccount = account
  localStorage.setItem(CURRENT_ACCOUNT_KEY, JSON.stringify(account))
  notifyAccountChanged()
}

export function clearCurrentAccount(): void {
  currentAccount = null
  localStorage.removeItem(CURRENT_ACCOUNT_KEY)
  notifyAccountChanged()
}

// Module scope, not a provider effect: a refused refresh must sign the person
// out even on a screen that mounts no account context, such as a story.
window.addEventListener(SESSION_EXPIRED, clearCurrentAccount)

// A sign-in or sign-out in another tab replaces the cookies under this one, so
// this tab must act as whoever that tab stored, never as who it last showed.
window.addEventListener('storage', (event) => {
  if (event.key !== CURRENT_ACCOUNT_KEY) return
  currentAccount = readStoredAccount()
  notifyAccountChanged()
})
