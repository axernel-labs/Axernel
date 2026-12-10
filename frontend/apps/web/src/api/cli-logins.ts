import { platformFetch } from './client'
import { APIErrorCode, type components } from './contract'
import { withRefusals, type Refusals } from './refusals'

type ApproveCLILoginRequest = components['schemas']['ApproveCLILoginRequest']
type DeclineCLILoginRequest = components['schemas']['DeclineCLILoginRequest']

const CLI_LOGINS = '/api/v1/users/current/cli-logins'

const CODE_REFUSALS: Refusals = {
  [APIErrorCode.not_found]: 'That code is wrong, already used or expired. Check your terminal, or run axernel login again.',
}

export async function approveCLILogin(input: ApproveCLILoginRequest): Promise<void> {
  await withRefusals(platformFetch<void>(`${CLI_LOGINS}/approve`, { method: 'POST', body: JSON.stringify(input) }), CODE_REFUSALS)
}

export async function declineCLILogin(input: DeclineCLILoginRequest): Promise<void> {
  await withRefusals(platformFetch<void>(`${CLI_LOGINS}/decline`, { method: 'POST', body: JSON.stringify(input) }), CODE_REFUSALS)
}
