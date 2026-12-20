import { describe, expect, it } from 'vitest'
import type { Environment, EnvironmentVersion } from '@/api/environments'
import { EnvironmentOwner } from '@/api/contract'
import { pinnedEnvironment, type EnvironmentChoice } from './environment-choices'

function version(id: string, number: number): EnvironmentVersion {
  return { id, version: number, spec: { image: 'image', resources: { cpu: 1, memoryMiB: 1024 } }, createdAt: '2026-12-01T09:00:00Z' }
}

function choice(name: string, versions: EnvironmentVersion[]): EnvironmentChoice {
  const environment: Environment = {
    id: name,
    owner: EnvironmentOwner.ENVIRONMENT_OWNER_PLATFORM,
    name,
    description: '',
    currentVersion: versions[versions.length - 1],
    createdAt: '2026-12-01T09:00:00Z',
    updatedAt: '2026-12-01T09:00:00Z',
  }
  return { environment, versions }
}

describe('pinnedEnvironment', () => {
  const choices = [choice('default', [version('d1', 1)]), choice('python', [version('p1', 1), version('p2', 2)])]

  it('names an older version of an environment', () => {
    const pinned = pinnedEnvironment(choices, 'p1')
    expect([pinned?.environment.name, pinned?.version.version]).toEqual(['python', 1])
  })

  it('finds nothing for a version no environment lists', () => {
    expect(pinnedEnvironment(choices, 'gone')).toBeUndefined()
  })
})
