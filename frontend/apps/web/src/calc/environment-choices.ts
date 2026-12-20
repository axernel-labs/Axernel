import type { Environment, EnvironmentVersion } from '@/api/environments'

/** An environment with every version of it, so an agent's pinned
 *  `environmentVersionId` can be named and a picker can offer older ones. */
export type EnvironmentChoice = { environment: Environment; versions: EnvironmentVersion[] }

export type PinnedEnvironment = { environment: Environment; version: EnvironmentVersion }

export function pinnedEnvironment(choices: EnvironmentChoice[], versionId: string): PinnedEnvironment | undefined {
  for (const { environment, versions } of choices) {
    const version = versions.find((candidate) => candidate.id === versionId)
    if (version) return { environment, version }
  }
  return undefined
}
