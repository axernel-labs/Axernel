import { Link } from 'react-router-dom'
import { nextStep, type GettingStartedStep } from '@/calc/getting-started'
import { EyebrowLabel, RailNode, TimelineRail } from '@/components/branded'
import { Button } from '@/components/ui/button'

/**
 * The way from an empty project to a first answer, on the same rail a
 * session's runs sit on: solid once done, a ring for what is still to do. Only
 * the next step carries a button, so the screen has one thing to press.
 */
export function GettingStarted({ steps }: { steps: GettingStartedStep[] }) {
  const next = nextStep(steps)
  return (
    <section className="flex flex-col gap-2">
      <EyebrowLabel tone="muted">Getting started</EyebrowLabel>
      <TimelineRail>
        {steps.map((step, index) => (
          <RailNode key={step.title} tone={step.done ? 'ok' : 'muted'} shape={step.done ? 'solid' : 'ring'} isLast={index === steps.length - 1}>
            <div className="flex items-start justify-between gap-4 pt-3">
              <div className="flex min-w-0 flex-col">
                <span className={step.done ? 'text-body text-fg-muted' : 'text-body font-medium text-foreground'}>{step.title}</span>
                <span className="text-meta text-fg-muted">{step.done ? 'Done' : step.detail}</span>
              </div>
              {step === next && (
                <Button asChild size="sm">
                  <Link to={step.to}>{step.action}</Link>
                </Button>
              )}
            </div>
          </RailNode>
        ))}
      </TimelineRail>
    </section>
  )
}
