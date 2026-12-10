import { Download, FileText } from 'lucide-react'
import { useEffect, useState } from 'react'
import { ArtifactStatusPhase } from '@/api/contract'
import { artifactContentPath, getArtifact, type Artifact } from '@/api/artifacts'
import type { AgentArtifactRequirement } from '@/api/agents'
import type { Run } from '@/api/runs'
import { formatBytes } from '@/calc/format-bytes'
import { EyebrowLabel } from '@/components/branded'
import { DownloadLink } from '@/components/shared/download-link'
import { cn } from '@/lib/utils'

const PHASE_TONE: Record<string, string> = {
  [ArtifactStatusPhase.Pending]: 'text-fg-muted',
  [ArtifactStatusPhase.Available]: 'text-success',
  [ArtifactStatusPhase.Failed]: 'text-danger',
}

/** The file a download saves as: the agent's declared file name, without the
 *  folders it sits in, the same name the platform's download sends. */
function downloadName(name: string, requirements: AgentArtifactRequirement[]): string {
  return requirements.find((requirement) => requirement.name === name)?.fileName.split('/').pop() ?? name
}

/**
 * The files the run published, beside its output: the name, how publishing
 * went, the size, and the download once it is available. Each is read again
 * whenever the run's phase moves, since publishing is the run's last step.
 * Draws nothing for a run that published none.
 */
export function RunArtifacts({ run, requirements }: { run: Run; requirements: AgentArtifactRequirement[] }) {
  const published = run.status.artifacts ?? []
  const [artifacts, setArtifacts] = useState<Record<string, Artifact>>({})
  const ids = published.map((artifact) => artifact.artifactId).join(',')

  useEffect(() => {
    if (!ids) return
    let cancelled = false
    Promise.all(ids.split(',').map((id) => getArtifact(id).catch(() => null))).then((read) => {
      if (!cancelled) setArtifacts(Object.fromEntries(read.flatMap((artifact) => (artifact ? [[artifact.id, artifact]] : []))))
    })
    return () => {
      cancelled = true
    }
  }, [ids, run.status.phase])

  if (published.length === 0) return null
  return (
    <section aria-label="Artifacts" className="flex flex-col gap-2">
      <EyebrowLabel tone="muted">Artifacts</EyebrowLabel>
      <ul className="flex flex-col gap-1.5">
        {published.map(({ name, artifactId }) => {
          const artifact = artifacts[artifactId]
          const phase = artifact?.status.phase
          return (
            <li key={artifactId} className="flex max-w-[560px] items-center gap-2 text-meta">
              <FileText aria-hidden="true" className="h-3.5 w-3.5 flex-none text-fg-muted" />
              <span className="flex-none font-mono font-medium text-foreground">{name}</span>
              {phase && <span className={cn('flex-none', PHASE_TONE[phase] ?? 'text-fg-muted')}>{phase}</span>}
              {artifact?.status.sizeBytes !== undefined && <span className="flex-none text-fg-muted">{formatBytes(artifact.status.sizeBytes)}</span>}
              {phase === ArtifactStatusPhase.Available && (
                <DownloadLink
                  href={artifactContentPath(artifactId)}
                  download={downloadName(name, requirements)}
                  className="ml-auto flex flex-none items-center gap-1 text-foreground underline decoration-border-strong underline-offset-4 hover:decoration-foreground"
                >
                  <Download aria-hidden="true" className="h-3.5 w-3.5" />
                  Download
                </DownloadLink>
              )}
            </li>
          )
        })}
      </ul>
    </section>
  )
}
