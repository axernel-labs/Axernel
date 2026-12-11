import { SessionState } from '@/api/contract'
import type { SessionMixEntry } from '@/calc/overview-stats'
import { SegmentBar, type SegmentTone } from '@/components/branded'
import { ROUTES } from '@/lib/routes'
import { OverviewCard } from './overview-card'
import { ProjectInventory, type InventoryItem } from './project-inventory'

const TONE: Record<SessionState, SegmentTone> = {
  [SessionState.SESSION_STATE_IDLE]: 'success',
  [SessionState.SESSION_STATE_RUNNING]: 'info',
  [SessionState.SESSION_STATE_REQUIRES_ACTION]: 'warn',
  [SessionState.SESSION_STATE_CLOSED]: 'neutral',
}

/** Every session of the project by the state it is in now, over what else the project holds. */
export function SessionMix({ mix, inventory }: { mix: SessionMixEntry[]; inventory: InventoryItem[] }) {
  const total = mix.reduce((sum, entry) => sum + entry.count, 0)
  return (
    <OverviewCard title="Sessions" sub={`${total.toLocaleString('en-US')} in this project`} link={{ label: 'All sessions', to: ROUTES.sessions }}>
      <SegmentBar segments={mix.map((entry) => ({ key: entry.state, label: entry.label, value: entry.count, tone: TONE[entry.state] }))} />
      <div className="mt-auto border-t border-border-subtle pt-4">
        <ProjectInventory items={inventory} />
      </div>
    </OverviewCard>
  )
}
