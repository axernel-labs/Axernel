import { MCPAuthenticationType } from '@/api/contract'

export const AUTHENTICATION_LABEL: Record<MCPAuthenticationType, string> = {
  [MCPAuthenticationType.none]: 'None',
  [MCPAuthenticationType.headers]: 'Headers',
  [MCPAuthenticationType.oauth]: 'OAuth',
}
