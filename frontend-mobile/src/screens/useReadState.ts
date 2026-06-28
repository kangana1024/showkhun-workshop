import { useCallback, useState } from '@lynx-js/react'

/**
 * useReadState tracks which alert rules the user has marked as read. The backend
 * has no read/unread concept on alert rules, so this is a client-side, in-memory
 * affordance for the current session.
 */
export function useReadState() {
  const [read, setRead] = useState<Record<string, boolean>>({})

  const isRead = useCallback((id: string) => Boolean(read[id]), [read])

  const markRead = useCallback((id: string) => {
    setRead((prev) => (prev[id] ? prev : { ...prev, [id]: true }))
  }, [])

  const toggleRead = useCallback((id: string) => {
    setRead((prev) => ({ ...prev, [id]: !prev[id] }))
  }, [])

  const markAllRead = useCallback((ids: string[]) => {
    setRead((prev) => {
      const next = { ...prev }
      for (const id of ids) next[id] = true
      return next
    })
  }, [])

  return { isRead, markRead, toggleRead, markAllRead }
}
