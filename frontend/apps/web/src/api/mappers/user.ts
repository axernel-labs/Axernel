import type { components } from '@/api/contract'

/** Who is signed in: what the shell shows and keys on. */
export type Account = Pick<components['schemas']['User'], 'id' | 'name' | 'email'>

export function mapUser(user: components['schemas']['User']): Account {
  return { id: user.id, name: user.name, email: user.email }
}
