// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { act, cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { clearCurrentAccount, setCurrentAccount } from '@/api/account-store'
import { SESSION_EXPIRED } from '@/lib/auth-events'
import { CurrentAccountProvider } from '@/contexts/current-account-context'
import { AccountGate } from './account-gate'

function renderGate(initialEntry: string) {
  render(
    <MemoryRouter initialEntries={[initialEntry]}>
      <CurrentAccountProvider>
        <Routes>
          <Route path="/sign-in" element={<p>Sign in form</p>} />
          <Route path="/sessions" element={<AccountGate>{<p>Sessions landing</p>}</AccountGate>} />
        </Routes>
      </CurrentAccountProvider>
    </MemoryRouter>,
  )
}

function signIn() {
  setCurrentAccount({ id: 'account-1', name: 'Ada Lovelace', email: 'ada@example.com' })
}

describe('the account gate', () => {
  beforeEach(() => {
    cleanup()
    clearCurrentAccount()
  })

  it('redirects an unauthenticated visit to Sign in', () => {
    renderGate('/sessions')

    expect(screen.getByText('Sign in form')).toBeInTheDocument()
  })

  it('renders the route once an account is stored, with no network round trip', () => {
    signIn()

    renderGate('/sessions')

    expect(screen.getByText('Sessions landing')).toBeInTheDocument()
  })

  it('sends the person back to Sign in when the login session can no longer be renewed', () => {
    signIn()
    renderGate('/sessions')

    act(() => void window.dispatchEvent(new Event(SESSION_EXPIRED)))

    expect(screen.getByText('Sign in form')).toBeInTheDocument()
  })

  it('sends the person to Sign in when another tab signs out', () => {
    signIn()
    renderGate('/sessions')

    act(() => {
      localStorage.removeItem('axernel.currentAccount')
      window.dispatchEvent(new StorageEvent('storage', { key: 'axernel.currentAccount' }))
    })

    expect(screen.getByText('Sign in form')).toBeInTheDocument()
  })
})
