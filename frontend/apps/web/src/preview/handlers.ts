import type { RequestHandler } from 'msw'
import { agentHandlers } from './handlers/agents'
import { artifactHandlers } from './handlers/artifacts'
import { authHandlers } from './handlers/auth'
import { computeProviderHandlers } from './handlers/compute-providers'
import { configuredModelHandlers } from './handlers/configured-models'
import { environmentHandlers } from './handlers/environments'
import { fileHandlers } from './handlers/files'
import { mcpHandlers } from './handlers/mcp'
import { modelProviderHandlers } from './handlers/model-providers'
import { organisationHandlers, previewOrganisation, previewOrganisationMembers } from './handlers/organisations'
import { projectHandlers } from './handlers/projects'
import { runHandlers } from './handlers/runs'
import { secretHandlers } from './handlers/secrets'
import { sessionHandlers } from './handlers/sessions'
import { skillBundleHandlers } from './handlers/skill-bundles'
import { userHandlers } from './handlers/users'

/** Every resource the preview stands in for, signed-in state excluded. Each
 *  feature extends its own resource's file. */
export function resourceHandlers(): RequestHandler[] {
  const organisationMembers = previewOrganisationMembers()
  return [
    ...userHandlers(), ...organisationHandlers(previewOrganisation(), organisationMembers), ...projectHandlers(organisationMembers),
    ...agentHandlers(), ...environmentHandlers(), ...sessionHandlers(),
    ...runHandlers(), ...artifactHandlers(), ...secretHandlers(), ...fileHandlers(), ...skillBundleHandlers(), ...mcpHandlers(),
    ...modelProviderHandlers(), ...configuredModelHandlers(), ...computeProviderHandlers(),
  ]
}

/** The browser preview: sign in, then every resource. */
export function previewHandlers(): RequestHandler[] {
  return [...authHandlers(), ...resourceHandlers()]
}
