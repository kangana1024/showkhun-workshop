import { useEffect, useState } from 'react'

/** Returns a debounced copy of `value` that updates `delay` ms after the last
 * change. Useful for search inputs so each keystroke doesn't fire a request. */
export function useDebounced<T>(value: T, delay = 300): T {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const id = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(id)
  }, [value, delay])
  return debounced
}
