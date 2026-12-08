import type { Agent } from '@/api/agents'
import { ALL, type SessionFilters } from '@/calc/filter-sessions'
import { SESSION_STATE_FILTERS } from '@/calc/session-state'
import { SearchField } from '@/components/branded'
import { humanise } from '@/components/branded/status-variant'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

const STATE_OPTIONS: SegmentedControlOption<string>[] = [{ value: ALL, label: 'All' }, ...SESSION_STATE_FILTERS.map((state) => ({ value: state, label: humanise(state) }))]

/** Search, state and agent. The state is the platform's own filter; the
 *  search and the agent narrow what it returned. */
export function SessionListToolbar({ filters, onFiltersChange, agents }: { filters: SessionFilters; onFiltersChange: (filters: SessionFilters) => void; agents: Agent[] }) {
  return (
    <div className="mb-3 flex flex-wrap items-center gap-3 border-b border-border-subtle pb-3">
      <SearchField value={filters.query} onChange={(query) => onFiltersChange({ ...filters, query })} placeholder="Search sessions" label="Search sessions" className="max-w-[300px]" />
      <SegmentedControl options={STATE_OPTIONS} value={filters.state} onValueChange={(state) => onFiltersChange({ ...filters, state })} aria-label="Filter by state" />
      <Select value={filters.agentId} onValueChange={(agentId) => onFiltersChange({ ...filters, agentId })}>
        <SelectTrigger aria-label="Filter by agent" className="w-[220px]">
          <SelectValue placeholder="All agents" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ALL}>All agents</SelectItem>
          {agents.map((agent) => (
            <SelectItem key={agent.id} value={agent.id}>
              {agent.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}
