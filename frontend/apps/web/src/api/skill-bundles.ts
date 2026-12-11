import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { withRefusals } from './refusals'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { organisationPath, seg } from './scope'

export type SkillBundle = components['schemas']['SkillBundle']
export type SkillBundleVersion = components['schemas']['SkillBundleVersion']
export type SkillBundleSource = components['schemas']['SkillBundleSource']
export type SkillBundleSourceInput = components['schemas']['SkillBundleSourceInput']
export type CreateSkillBundleRequest = components['schemas']['CreateSkillBundleRequest']
export type UpdateSkillBundleRequest = components['schemas']['UpdateSkillBundleRequest']

function bundlesPath(): string {
  return `${organisationPath()}/skill-bundles`
}

export async function listSkillBundles(page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<SkillBundle>> {
  return platformFetch<Page<SkillBundle>>(`${bundlesPath()}?${pageQuery(page, pageSize)}`)
}

export function listAllSkillBundles(): Promise<SkillBundle[]> {
  return fetchAllPages(listSkillBundles)
}

/** An archive source names an organisation file uploaded first
 *  (`uploadFile('organisation', file)`). */
export async function createSkillBundle(input: CreateSkillBundleRequest): Promise<SkillBundle> {
  return withRefusals(
    platformFetch<SkillBundle>(bundlesPath(), { method: 'POST', body: JSON.stringify(input) }),
    { [APIErrorCode.already_exists]: `A skill bundle named ${input.name} already exists. Pick another name, or open it and save a new version.` },
  )
}

export async function getSkillBundle(bundleId: string): Promise<SkillBundle> {
  return platformFetch<SkillBundle>(`${bundlesPath()}/${seg(bundleId)}`)
}

/** Saves a new version (a POST, by the API's design). Omitting the
 *  description clears it. */
export async function updateSkillBundle(bundleId: string, input: UpdateSkillBundleRequest): Promise<SkillBundle> {
  return platformFetch<SkillBundle>(`${bundlesPath()}/${seg(bundleId)}`, { method: 'POST', body: JSON.stringify(input) })
}

export async function listSkillBundleVersions(bundleId: string, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<SkillBundleVersion>> {
  return platformFetch<Page<SkillBundleVersion>>(`${bundlesPath()}/${seg(bundleId)}/versions?${pageQuery(page, pageSize)}`)
}

/** Every version, oldest first. */
export function listAllSkillBundleVersions(bundleId: string): Promise<SkillBundleVersion[]> {
  return fetchAllPages((page, pageSize) => listSkillBundleVersions(bundleId, page, pageSize))
}
