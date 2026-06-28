import { useEffect, useState } from 'react'

/** Returns the current epoch-ms time, refreshed every `intervalMs`. Lets a
 * component derive time-based state (e.g. "is this live?") reactively without
 * reading Date.now() during render. */
export function useNow(intervalMs = 1_000): number {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), intervalMs)
    return () => clearInterval(id)
  }, [intervalMs])
  return now
}
