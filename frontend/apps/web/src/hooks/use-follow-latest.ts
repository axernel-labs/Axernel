import { useEffect, useRef, useState } from 'react'

const BOTTOM_THRESHOLD_PX = 24

/**
 * Keeps a scroller whose newest content is at its end on that end: it opens
 * there, stays there as content grows, and jumps there when `latest` changes.
 * Scrolling up or pressing something in the content leaves it where it is
 * until the reader is back at the end. Without `latest` it does nothing.
 */
export function useFollowLatest(latest: string | undefined) {
  const scrollerRef = useRef<HTMLDivElement>(null)
  const contentRef = useRef<HTMLDivElement>(null)
  const following = useRef(true)
  const last = useRef({ top: 0, height: 0 })
  const [away, setAway] = useState(false)

  function toLatest() {
    const scroller = scrollerRef.current!
    following.current = true
    scroller.scrollTop = scroller.scrollHeight
    last.current = { top: scroller.scrollTop, height: scroller.scrollHeight }
    setAway(false)
  }

  function measure() {
    const { scrollHeight, scrollTop, clientHeight } = scrollerRef.current!
    const atEnd = scrollHeight - scrollTop - clientHeight <= BOTTOM_THRESHOLD_PX
    // Content that grows leaves the end behind, and content that changes size
    // can move the scroller itself. Only a move up over the same content is
    // the reader leaving.
    if (atEnd) following.current = true
    else if (scrollTop < last.current.top && scrollHeight === last.current.height) following.current = false
    last.current = { top: scrollTop, height: scrollHeight }
    setAway(!atEnd && !following.current)
  }

  useEffect(() => {
    if (latest === undefined) return
    const content = contentRef.current!
    // What was pressed may open and grow; keep it in view. A native listener,
    // since React sends a portal's events to where it was rendered from.
    const stay = () => {
      following.current = false
    }
    toLatest()
    content.addEventListener('click', stay, true)
    const observer = new ResizeObserver(() => (following.current ? toLatest() : measure()))
    observer.observe(scrollerRef.current!)
    observer.observe(content)
    return () => {
      observer.disconnect()
      content.removeEventListener('click', stay, true)
    }
  }, [latest])

  return {
    scrollerRef,
    contentRef,
    away: latest !== undefined && away,
    toLatest,
    onScroll: measure,
  }
}
