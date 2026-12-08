import * as React from 'react'
import { type Account, getCurrentAccount } from '@/api/account-store'
import { signOut } from '@/api/auth'
import { ACCOUNT_CHANGED } from '@/lib/auth-events'

interface CurrentAccountValue {
  account: Account | null
  signOut: () => Promise<void>
}

const CurrentAccountContext = React.createContext<CurrentAccountValue | undefined>(undefined)

export function CurrentAccountProvider({ children }: { children: React.ReactNode }) {
  const [account, setAccount] = React.useState(getCurrentAccount)

  // Sign in, sign up and sign out land after this provider mounted, and
  // client-side navigation does not remount it. A login session the platform
  // refuses to renew clears the stored account with no navigation at all.
  React.useEffect(() => {
    const onChange = () => setAccount(getCurrentAccount())
    window.addEventListener(ACCOUNT_CHANGED, onChange)
    return () => window.removeEventListener(ACCOUNT_CHANGED, onChange)
  }, [])

  const value = React.useMemo<CurrentAccountValue>(() => ({ account, signOut }), [account])

  return <CurrentAccountContext.Provider value={value}>{children}</CurrentAccountContext.Provider>
}

export function useCurrentAccount(): CurrentAccountValue {
  const value = React.useContext(CurrentAccountContext)
  if (!value) throw new Error('useCurrentAccount must be used within a CurrentAccountProvider')
  return value
}
