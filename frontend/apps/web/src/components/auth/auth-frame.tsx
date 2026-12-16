import type { ReactNode } from 'react'
import { AxernelMark } from '@/components/branded'
import { Card } from '@/components/ui/card'
import { cn } from '@/lib/utils'

/** Sign in, Sign up and the approval pages stand outside the shell: the paper frame, one card, the brand band on top.
 *  `body` never scrolls, so the frame does. `scroll-pb-24` keeps a focused control clear of a page's pinned buttons. */
export function AuthFrame({ title, wide, children }: { title: string; wide?: boolean; children: ReactNode }) {
  return (
    <main data-slot="auth-frame" className="flex h-screen items-center-safe justify-center scroll-pb-24 overflow-y-auto bg-background px-4 py-10">
      <Card className={cn('max-w-full gap-0 py-0', wide ? 'w-[1160px]' : 'w-[400px]')}>
        <div data-slot="auth-brand" className="flex h-16 items-center border-b border-border-subtle px-6">
          <AxernelMark />
        </div>
        <div className="flex flex-col gap-5 p-6">
          <h1 className="text-title font-medium text-foreground">{title}</h1>
          {children}
        </div>
      </Card>
    </main>
  )
}
