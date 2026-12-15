import type { ReactNode } from 'react'
import { AxernelMark } from '@/components/branded'
import { Card } from '@/components/ui/card'

/**
 * Sign in and Sign up stand outside the shell: the paper frame, one card, the brand band on top.
 *
 * The frame is the screen's only scroller, because the document never scrolls
 * (see `body, #root` in index.css) and a card taller than the screen, such as
 * the CLI approval page with its grants, would otherwise lose its foot. The
 * card centres itself with auto margins rather than `items-center`: centring
 * on a scroll container clips the top of whatever overflows.
 */
export function AuthFrame({ title, children }: { title: string; children: ReactNode }) {
  return (
    <main data-slot="auth-frame" className="flex h-screen items-start justify-center overflow-y-auto bg-background px-4 py-10">
      <Card className="my-auto w-[400px] max-w-full gap-0 py-0">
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
