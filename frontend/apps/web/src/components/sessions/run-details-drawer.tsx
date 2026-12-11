import { useState } from 'react'
import type { Run, RunEvent } from '@/api/runs'
import { absoluteAge, DetailList, DetailRow } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { Drawer, DrawerActions, DrawerBody, DrawerContent, DrawerFooter, DrawerHeader } from '@/components/ui/drawer'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useRunAudit } from '@/hooks/use-run-audit'
import { RawRecordList } from './raw-event-list'

type Tab = 'events' | 'audit'

/**
 * Per-run diagnostics at the drawer's `work` width: ids and timings, then the
 * raw live activity events this page received, and the audit stream (the
 * redacted tool inputs and outputs), read only while its tab is showing.
 */
export function RunDetailsDrawer({ run, number, rawEvents, open, onClose }: { run: Run; number: number; rawEvents: RunEvent[]; open: boolean; onClose: () => void }) {
  const [tab, setTab] = useState<Tab>('events')
  const audit = useRunAudit(run.sessionId, run.id, open && tab === 'audit')
  const auditEmpty =
    audit.status === 'loading' ? 'Reading the audit stream.' : audit.status === 'unavailable' ? `The audit stream is unavailable. ${audit.message}` : 'This run used no tools.'

  return (
    <Drawer open={open} onOpenChange={(next) => !next && onClose()}>
      <DrawerContent size="work">
        <DrawerHeader title={`Run ${number} details`} />
        <DrawerBody>
          <DetailList>
            <DetailRow label="Run id">
              <span className="font-mono">{run.id}</span>
            </DetailRow>
            <DetailRow label="Created">{absoluteAge(run.createdAt)}</DetailRow>
            <DetailRow label="Agent started">{absoluteAge(run.status.executionStartedAt)}</DetailRow>
            <DetailRow label="Agent finished">{absoluteAge(run.status.executionCompletedAt)}</DetailRow>
            <DetailRow label="Completed">{absoluteAge(run.status.completedAt)}</DetailRow>
            <DetailRow label="Cancel requested">{absoluteAge(run.cancellationRequestedAt)}</DetailRow>
            <DetailRow label="Time limit">{`${run.spec.timeoutMinutes} min`}</DetailRow>
          </DetailList>
          <Tabs value={tab} onValueChange={(value) => setTab(value as Tab)}>
            <TabsList>
              <TabsTrigger value="events">Events</TabsTrigger>
              <TabsTrigger value="audit">Audit</TabsTrigger>
            </TabsList>
            <TabsContent value="events" className="pt-4">
              <RawRecordList label="Events" records={rawEvents} empty="No events were received for this run." />
            </TabsContent>
            <TabsContent value="audit" className="pt-4">
              {audit.status === 'unavailable' && audit.records.length > 0 && (
                <p role="alert" className="pb-3 text-meta text-danger">
                  The audit stream stopped early. {audit.message} These records may be incomplete.
                </p>
              )}
              <RawRecordList label="Audit records" records={audit.records} empty={auditEmpty} />
            </TabsContent>
          </Tabs>
        </DrawerBody>
        <DrawerFooter>
          <DrawerActions>
            <Button variant="outline" onClick={onClose}>
              Close
            </Button>
          </DrawerActions>
        </DrawerFooter>
      </DrawerContent>
    </Drawer>
  )
}
