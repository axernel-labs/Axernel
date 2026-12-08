import { describe, expect, it } from 'vitest'
import type { Environment } from '@/api/environments'
import { EnvironmentOwner } from '@/api/contract'
import {
  blankEnvironmentDraft,
  draftFromEnvironment,
  environmentDraftProblems,
  resourcesLabel,
  toolsProblem,
  updateEnvironmentRequestFromDraft,
  variablesProblem,
} from './environment-draft'

function environment(): Environment {
  return {
    id: 'environment-1',
    owner: EnvironmentOwner.ENVIRONMENT_OWNER_PROJECT,
    projectId: 'project-1',
    name: 'python',
    description: 'Python with uv.',
    currentVersion: {
      id: 'version-1',
      version: 3,
      spec: {
        image: 'ghcr.io/acme/python:3.13',
        resources: { cpu: 2, memoryMiB: 4096 },
        variables: { PIP_INDEX_URL: 'https://pypi.example.com' },
        tools: [{ name: 'uv', description: 'Python package manager' }],
      },
      createdAt: '2026-12-01T09:00:00Z',
    },
    createdAt: '2026-12-01T09:00:00Z',
    updatedAt: '2026-12-01T09:00:00Z',
  }
}

describe('environmentDraftProblems', () => {
  it('asks for a name and an image on a blank draft', () => {
    expect(Object.keys(environmentDraftProblems(blankEnvironmentDraft()))).toEqual(['name', 'image'])
  })

  it.each([
    [0, 'cpu'],
    [1.5, 'cpu'],
  ])('refuses %s CPU', (cpu, field) => {
    expect(environmentDraftProblems({ ...draftFromEnvironment(environment()), cpu })).toHaveProperty(field)
  })

  it('names a variable set twice', () => {
    expect(variablesProblem([{ key: 'A', value: '1' }, { key: 'A', value: '2' }])).toBe('Variable A is set more than once.')
  })

  it('asks for a description on every tool', () => {
    expect(toolsProblem([{ key: 'uv', value: '' }])).toBe('Every tool needs a name and a description.')
  })
})

describe('updateEnvironmentRequestFromDraft', () => {
  it('sends the spec back unchanged when nothing was edited', () => {
    const loaded = environment()
    expect(updateEnvironmentRequestFromDraft(draftFromEnvironment(loaded), 3)).toEqual({
      baseVersion: 3,
      name: 'python',
      description: 'Python with uv.',
      spec: loaded.currentVersion.spec,
    })
  })
})

describe('resourcesLabel', () => {
  it.each([
    [{ cpu: 2, memoryMiB: 2048 }, '2 CPU, 2 GiB'],
    [{ cpu: 1, memoryMiB: 1536 }, '1 CPU, 1536 MiB'],
  ])('shows %o as %s', (resources, label) => {
    expect(resourcesLabel(resources)).toBe(label)
  })
})
