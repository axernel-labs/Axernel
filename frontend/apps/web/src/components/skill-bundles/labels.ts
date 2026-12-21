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
  if (source.github) return `${source.github.url.replace(/(\.git)?\/*$/, '')}/tree/${source.github.ref}${source.github.path ? `/${source.github.path}` : ''}`
  return source.archive?.fileId ?? ''
}
