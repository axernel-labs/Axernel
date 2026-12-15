import { cdp } from 'vitest/browser'

/**
 * Whether the whole of an element is on screen right now. A rectangle clipped
 * by the viewport still reports its full size, so the test has to ask.
 */
export function inViewport(element: Element): boolean {
  const rect = element.getBoundingClientRect()
  return rect.top >= 0 && rect.bottom <= window.innerHeight
}

/**
 * A mouse wheel over an element, which is the one user gesture a browser test
 * cannot make for itself: `scrollTop`, `focus()` and `scrollIntoView` move an
 * `overflow: hidden` container too, so only a wheel tells scrolling that works
 * for a person apart from scrolling a script can force.
 *
 * `cdp()` is typed as an empty interface, so the one command this needs is
 * spelled out here rather than cast at every call site.
 */
interface Wheel {
  send(
    method: 'Input.dispatchMouseEvent',
    params: { type: 'mouseWheel'; x: number; y: number; deltaX: number; deltaY: number },
  ): Promise<unknown>
}

const clamp = (value: number, low: number, high: number) => Math.min(Math.max(value, low), high)

/** `deltaY` is positive downward, in CSS pixels. */
export async function wheel(element: Element, deltaY: number) {
  const rect = element.getBoundingClientRect()
  const session = cdp() as unknown as Wheel
  await session.send('Input.dispatchMouseEvent', {
    type: 'mouseWheel',
    x: Math.round(rect.left + rect.width / 2),
    y: Math.round(clamp(rect.top + rect.height / 2, 1, window.innerHeight - 1)),
    deltaX: 0,
    deltaY,
  })
}
