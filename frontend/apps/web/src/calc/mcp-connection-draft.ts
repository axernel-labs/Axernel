import { MCPAuthenticationType, MCPTransport } from '@/api/contract'
import type { CreateMCPConnectionRequest } from '@/api/mcp-connections'
import { isHttpUrl } from './form-rules'
import { missingSentence } from './list-in-words'

export type MCPConnectionDraft = {
  name: string
  description: string
  endpointUrl: string
  authentication: MCPAuthenticationType | ''
  /** Header names, separated by commas. */
  requiredHeaders: string
  oauthClientId: string
  oauthClientSecret: string
  oauthAuthorizationUrl: string
  oauthTokenUrl: string
  /** Scopes, separated by spaces or commas. */
  oauthScopes: string
}

export const ENDPOINT_NOT_HTTP = 'The endpoint URL must start with http:// or https://'
export const OAUTH_URL_NOT_HTTP = 'The OAuth authorization and token URLs must start with http:// or https://'
export const SECRET_WITHOUT_CLIENT = 'An OAuth client secret needs its client id'
export const DUPLICATE_HEADER = 'Each header name can appear only once'

export const emptyMCPConnectionDraft = (): MCPConnectionDraft => ({
  name: '', description: '', endpointUrl: '', authentication: '', requiredHeaders: '', oauthClientId: '', oauthClientSecret: '',
  oauthAuthorizationUrl: '', oauthTokenUrl: '', oauthScopes: '',
})

/** The words of a list typed with commas or spaces between them. */
export function wordList(text: string, separator: RegExp): string[] {
  return text.split(separator).map((word) => word.trim()).filter(Boolean)
}

const headerNames = (draft: MCPConnectionDraft) => wordList(draft.requiredHeaders, /,/)

export function mcpConnectionProblem(draft: MCPConnectionDraft): string | null {
  const isHeaders = draft.authentication === MCPAuthenticationType.headers
  const unpicked = draft.authentication ? null : 'Pick how it authenticates'
  const missing = missingSentence('Enter', [
    ...(draft.name.trim() ? [] : ['a name']),
    ...(draft.endpointUrl.trim() ? [] : ['an endpoint URL']),
    ...(isHeaders && headerNames(draft).length === 0 ? ['the header names it needs'] : []),
  ])
  if (missing || unpicked) return [missing, unpicked].filter(Boolean).join('. ')
  if (!isHttpUrl(draft.endpointUrl)) return ENDPOINT_NOT_HTTP
  if (isHeaders) {
    const lower = headerNames(draft).map((name) => name.toLowerCase())
    if (new Set(lower).size !== lower.length) return DUPLICATE_HEADER
  }
  if (draft.authentication === MCPAuthenticationType.oauth) {
    if ([draft.oauthAuthorizationUrl, draft.oauthTokenUrl].some((url) => url.trim() && !isHttpUrl(url))) return OAUTH_URL_NOT_HTTP
    if (draft.oauthClientSecret && !draft.oauthClientId.trim()) return SECRET_WITHOUT_CLIENT
  }
  return null
}

function oauth(draft: MCPConnectionDraft) {
  const scopes = wordList(draft.oauthScopes, /[\s,]+/)
  return {
    ...(draft.oauthClientId.trim() ? { clientId: draft.oauthClientId.trim() } : {}),
    ...(draft.oauthAuthorizationUrl.trim() ? { authorizationUrl: draft.oauthAuthorizationUrl.trim() } : {}),
    ...(draft.oauthTokenUrl.trim() ? { tokenUrl: draft.oauthTokenUrl.trim() } : {}),
    ...(scopes.length ? { scopes } : {}),
  }
}

/** OAuth settings left blank fall back to the gateway's own discovery. */
export function toCreateMCPConnection(draft: MCPConnectionDraft): CreateMCPConnectionRequest {
  const type = draft.authentication as MCPAuthenticationType
  return {
    name: draft.name.trim(),
    ...(draft.description.trim() ? { description: draft.description.trim() } : {}),
    endpointUrl: draft.endpointUrl.trim(),
    transport: MCPTransport.streamable_http,
    authentication: {
      type,
      ...(type === MCPAuthenticationType.headers ? { headers: { requiredHeaders: headerNames(draft) } } : {}),
      ...(type === MCPAuthenticationType.oauth ? { oauth: oauth(draft) } : {}),
    },
    ...(type === MCPAuthenticationType.oauth && draft.oauthClientSecret ? { oauthClientSecret: draft.oauthClientSecret } : {}),
  }
}
