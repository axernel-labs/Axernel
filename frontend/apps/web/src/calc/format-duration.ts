/** Whole hours and whole minutes get the friendly word; anything else falls
 *  back to the parts that make it up. */
export function formatDuration(totalSeconds: number): string {
  if (totalSeconds === 0) return '0s'

  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor((totalSeconds % 3600) / 60)
  const seconds = totalSeconds % 60

  if (hours > 0 && minutes === 0 && seconds === 0) return `${hours}h`
  if (hours === 0 && seconds === 0) return `${minutes} min`

  return [hours && `${hours}h`, minutes && `${minutes}m`, seconds && `${seconds}s`].filter(Boolean).join(' ')
}
