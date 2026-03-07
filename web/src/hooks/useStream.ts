import { useEffect, useRef, useState } from 'react'

/**
 * useStream opens a Server-Sent Events connection to the given URL and
 * incrementally appends chunks to a string buffer.
 *
 * TODO(P8.4b): extend with error handling, reconnect logic, and close on unmount.
 */
export function useStream(url: string | null) {
  const [content, setContent] = useState('')
  const [done, setDone] = useState(false)
  const esRef = useRef<EventSource | null>(null)

  useEffect(() => {
    if (!url) return
    setContent('')
    setDone(false)

    const es = new EventSource(url)
    esRef.current = es

    es.onmessage = (e) => {
      setContent((prev) => prev + e.data)
    }

    es.onerror = () => {
      es.close()
      setDone(true)
    }

    es.addEventListener('done', () => {
      es.close()
      setDone(true)
    })

    return () => {
      es.close()
    }
  }, [url])

  return { content, done }
}
