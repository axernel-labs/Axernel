import { SkillBundleSourceType } from '@/api/contract'
import type { SkillBundleSource } from '@/api/skill-bundles'

export const SOURCE_LABEL: Record<SkillBundleSourceType, string> = {
  [SkillBundleSourceType.inline]: 'SKILL.md text',
  [SkillBundleSourceType.archive]: 'Archive file',
  [SkillBundleSourceType.github]: 'GitHub',
}

/** The machine address of a source: the folder at its ref as GitHub links
 *  it, or the organisation file the skills are stored in. */
export function sourceAddress(source: SkillBundleSource): string {
  if (source.github) return `${source.github.url.replace(/\/+$/, '')}/tree/${source.github.ref}${source.github.path ? `/${source.github.path}` : ''}`
  return source.archive?.fileId ?? source.inline?.fileId ?? ''
}

/** The organisation file holding the skills, when the platform stores one. */
export const storedFileId = (source: SkillBundleSource) => source.archive?.fileId ?? source.inline?.fileId
