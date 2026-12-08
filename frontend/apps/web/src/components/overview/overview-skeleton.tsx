import { Skeleton } from '@/components/ui/skeleton'

/** The dashboard's own shape while it loads: three figures, the chart beside what needs attention, then two blocks. */
export function OverviewSkeleton() {
  return (
    <div aria-hidden className="flex flex-col gap-4">
      <div className="grid grid-cols-3 gap-4">
        {[0, 1, 2].map((block) => (
          <Skeleton key={block} className="h-[130px] rounded-lg" />
        ))}
      </div>
      <div className="grid grid-cols-1 gap-4 @3xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <Skeleton className="h-[290px] rounded-lg" />
        <Skeleton className="h-[290px] rounded-lg" />
      </div>
      <div className="grid grid-cols-1 gap-4 @3xl:grid-cols-2">
        <Skeleton className="h-[240px] rounded-lg" />
        <Skeleton className="h-[240px] rounded-lg" />
      </div>
    </div>
  )
}
