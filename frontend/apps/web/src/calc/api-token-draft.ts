import type { APIToken, CreateAPITokenRequest } from '@/api/users'

/** One resource's grants, `runs:read` and `runs:create` under `runs`. */
export type GrantGroup = { resource: string; label: string; grants: { grant: string; action: string }[] }

/** Grants grouped by the resource before the colon, in the order the platform listed them. */
export function groupGrants(grants: string[]): GrantGroup[] {
  const groups = new Map<string, GrantGroup>()
  for (const grant of grants) {
    const [resource, action = grant] = grant.split(':')
    const words = resource.replace(/_/g, ' ').replace(/\bmcp\b/, 'MCP')
    const group = groups.get(resource) ?? { resource, label: words.charAt(0).toUpperCase() + words.slice(1), grants: [] }
    group.grants.push({ grant, action: action.replace(/_/g, ' ') })
    groups.set(resource, group)
  }
  return [...groups.values()]
}

export const NEVER = 'never'
export type Expiry = typeof NEVER | '30' | '90' | '365'

export const EXPIRY_OPTIONS: { value: Expiry; label: string }[] = [
  { value: '30', label: '30 days' },
  { value: '90', label: '90 days' },
  { value: '365', label: '1 year' },
  { value: NEVER, label: 'Never' },
]

export type APITokenScope = Pick<CreateAPITokenRequest, 'projectIds' | 'projectGrants' | 'organisationGrants'>
export type APITokenDraft = APITokenScope & { name: string; expiry: Expiry }

export function initialAPITokenScope(): APITokenScope {
  return { projectIds: [], projectGrants: [], organisationGrants: [] }
}

export function initialAPITokenDraft(): APITokenDraft {
  return { name: '', expiry: '90', ...initialAPITokenScope() }
}

/** Everything still missing, all at once (§9). Empty when the draft can be sent. */
export function apiTokenProblems(draft: APITokenDraft): string[] {
  const problems = tokenScopeProblems(draft)
  if (!draft.name.trim()) problems.unshift('enter a name')
  return problems
}

export function tokenScopeProblems(draft: APITokenScope): string[] {
  const problems: string[] = []
  if (draft.projectGrants.length === 0 && draft.organisationGrants.length === 0) problems.push('choose at least one permission')
  if (draft.projectGrants.length > 0 && draft.projectIds.length === 0) problems.push('select at least one project for the project permissions')
  return problems
}

const DAY_MS = 24 * 60 * 60 * 1000

export function toCreateAPIToken(draft: APITokenDraft, now: Date): CreateAPITokenRequest {
  return {
    name: draft.name.trim(),
    ...(draft.expiry === NEVER ? {} : { expiresAt: new Date(now.getTime() + Number(draft.expiry) * DAY_MS).toISOString() }),
    // The projects also limit which projects the token can list.
    projectIds: draft.projectIds,
    projectGrants: draft.projectIds.length ? draft.projectGrants : [],
    organisationGrants: draft.organisationGrants,
  }
}

export const TOKEN_STATE = { active: 'Active', expired: 'Expired', revoked: 'Revoked' } as const
export type TokenState = keyof typeof TOKEN_STATE

/** Revoked outranks expired: a revoked token was ended on purpose. */
export function tokenState(token: Pick<APIToken, 'expiresAt' | 'revokedAt'>, now: Date): TokenState {
  if (token.revokedAt) return 'revoked'
  if (token.expiresAt && Date.parse(token.expiresAt) <= now.getTime()) return 'expired'
  return 'active'
}

/** Toggles one value in a list, keeping the rest in order. */
export function toggled(list: string[], value: string, on: boolean): string[] {
  return on ? [...list.filter((item) => item !== value), value] : list.filter((item) => item !== value)
}

/** `Mar 9, 2027`, or `Never` for a token without an expiry. */
export function expiryLabel(expiresAt?: string): string {
  return expiresAt ? new Date(expiresAt).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' }) : 'Never'
}
