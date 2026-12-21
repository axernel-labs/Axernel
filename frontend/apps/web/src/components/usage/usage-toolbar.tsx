import type { Agent } from '@/api/agents'
import { ALL_AGENTS, INITIAL_USAGE_FILTERS, USAGE_PERIOD_OPTIONS, hasUsageFilters, type UsageFilters } from '@/calc/usage-totals'
import { Button } from '@/components/ui/button'
import { SegmentedControl } from '@/components/ui/segmented-control'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

/** The Usage page's filters. Every figure, bar and row below answers to
 *  them, so the way back to the defaults shows the moment one is set. */
export function UsageToolbar({
  filters,
  onFiltersChange,
  agents,
}: {
  filters: UsageFilters
  onFiltersChange: (filters: UsageFilters) => void
  agents: Pick<Agent, 'id' | 'name'>[]
}) {
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
      <SegmentedControl options={USAGE_PERIOD_OPTIONS} value={filters.period} onValueChange={(period) => onFiltersChange({ ...filters, period })} aria-label="Period" />
      <Select value={filters.agentId} onValueChange={(agentId) => onFiltersChange({ ...filters, agentId })}>
        <SelectTrigger aria-label="Filter by agent" className="w-[180px]">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ALL_AGENTS}>All agents</SelectItem>
          {agents.map((agent) => (
            <SelectItem key={agent.id} value={agent.id}>
              {agent.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {hasUsageFilters(filters) && (
        <Button variant="ghost" onClick={() => onFiltersChange(INITIAL_USAGE_FILTERS)}>
          Reset filters
        </Button>
      )}
    </div>
  )
}
