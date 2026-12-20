import { Link } from 'react-router-dom'
import { EnvironmentOwner } from '@/api/contract'
import type { Environment, EnvironmentVersion } from '@/api/environments'
import { ENVIRONMENT_OWNER_LABEL, memoryLabel } from '@/calc/environment-draft'
import { VersionHistory } from '@/components/shared/version-history'
import { absoluteAge, AlertBanner, BlockedAction, DetailList, DetailRow, PageHeader, relativeAge } from '@/components/branded'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { editEnvironmentPath, ROUTES } from '@/lib/routes'

/** The `/environments/:environmentId` body: one version of the environment,
 *  the current one unless an older one was picked from its history. */
export function EnvironmentDetail({
  environment,
  shown,
  versions,
  onShowCurrent,
}: {
  environment: Environment
  shown: EnvironmentVersion
  versions: EnvironmentVersion[]
  onShowCurrent: () => void
}) {
  const current = environment.currentVersion
  const { image, resources, variables = {}, tools = [] } = shown.spec
  const platform = environment.owner === EnvironmentOwner.ENVIRONMENT_OWNER_PLATFORM

  return (
    <div className="flex flex-col">
      <PageHeader
        title={environment.name}
        subtitle={environment.description}
        back={{ to: ROUTES.environments, label: 'Environments' }}
        identity={<Badge variant="secondary">{`Version ${current.version}`}</Badge>}
        actions={
          <BlockedAction reason={platform ? 'The platform manages this environment. Create a project environment to change one.' : null}>
            <Button asChild={!platform}>{platform ? 'Edit' : <Link to={editEnvironmentPath(environment.id)}>Edit</Link>}</Button>
          </BlockedAction>
        }
      />
      {shown.id !== current.id && (
        <AlertBanner tone="info" action={{ label: 'Show the current version', onClick: onShowCurrent }}>
          {`You are reading version ${shown.version}. Version ${current.version} is current, and new agents pin it.`}
        </AlertBanner>
      )}
      <div className="flex gap-8">
        <div className="flex min-w-0 max-w-[760px] flex-1 flex-col gap-8">
          <DetailList>
            <DetailRow label="Owner">{ENVIRONMENT_OWNER_LABEL[environment.owner]}</DetailRow>
            <DetailRow label="Image">
              <span className="min-w-0 truncate font-mono" title={image}>
                {image}
              </span>
            </DetailRow>
            <DetailRow label="CPU">{`${resources.cpu}`}</DetailRow>
            <DetailRow label="Memory">{memoryLabel(resources.memoryMiB)}</DetailRow>
            <DetailRow label="Saved" title={absoluteAge(shown.createdAt) ?? undefined}>
              {relativeAge(shown.createdAt)}
            </DetailRow>
          </DetailList>

          <section aria-labelledby="environment-variables" className="flex flex-col gap-2">
            <h2 id="environment-variables" className="text-name font-medium text-foreground">
              Variables
            </h2>
            {Object.keys(variables).length === 0 ? (
              <p className="text-body text-fg-muted">No variables set.</p>
            ) : (
              <DetailList>
                {Object.entries(variables).map(([name, value]) => (
                  <DetailRow key={name} label={name}>
                    <span className="min-w-0 truncate font-mono" title={value}>
                      {value}
                    </span>
                  </DetailRow>
                ))}
              </DetailList>
            )}
          </section>

          <section aria-labelledby="environment-tools" className="flex flex-col gap-2">
            <h2 id="environment-tools" className="text-name font-medium text-foreground">
              Tools
            </h2>
            {tools.length === 0 ? (
              <p className="text-body text-fg-muted">No tools declared.</p>
            ) : (
              <ul className="flex flex-col gap-2">
                {tools.map((tool) => (
                  <li key={tool.name} className="flex flex-col">
                    <span className="font-mono text-body font-medium text-foreground">{tool.name}</span>
                    <span className="text-meta text-fg-2">{tool.description}</span>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>
        <div className="flex w-[320px] flex-none flex-col gap-4">
          <VersionHistory versions={versions} currentId={current.id} shownId={shown.id} />
        </div>
      </div>
    </div>
  )
}
