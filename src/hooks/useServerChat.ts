// React-хук серверного чата: состояние, загрузка, отправка и обновление сообщений.
import { useCallback, useEffect, useRef, useState } from 'react'
import { ChatApiError, readMessages, sendMessage, type ChatMessage } from '../api/messages'
import { chatError, isCancelled, mergeMessages } from '../api/chat-state'
import { subscribeChat } from '../api/live-chat'

export function useServerChat(number: string) {
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [ready, setReady] = useState(false)
  const [sending, setSending] = useState(false)
  const [closed, setClosed] = useState(false)
  // Курсор хранит номер последнего прочитанного сообщения.
  const cursor = useRef('0')
  const reading = useRef<AbortController | null>(null)
  const posting = useRef(false)
  const lifetime = useRef<AbortController | null>(null)

  // Получаем новые страницы истории, не создавая параллельных загрузок.
  const refresh = useCallback(async () => {
    const controller = lifetime.current
    if (!controller || controller.signal.aborted || reading.current === controller) return
    reading.current = controller
    try {
      let more = true
      while (more && !controller.signal.aborted) {
        const page = await readMessages(number, cursor.current, controller.signal)
        if (controller.signal.aborted) return
        if (page.hasMore && page.nextCursor === cursor.current) throw new Error('Cursor did not advance')
        cursor.current = page.nextCursor
        setMessages(current => mergeMessages(current, page.messages))
        more = page.hasMore
      }
      setError('')
      setReady(true)
    } catch (cause) {
      if (!controller.signal.aborted && !isCancelled(cause)) setError(chatError(cause))
    } finally {
      if (reading.current === controller) reading.current = null
      if (!controller.signal.aborted) setLoading(false)
    }
  }, [number])

  useEffect(() => {
    const controller = new AbortController()
    lifetime.current = controller
    void refresh()
    // Подписываемся на новые сообщения через WebSocket.
    const unsubscribe=subscribeChat('/api/appeals/ws',number,page=>setMessages(current=>mergeMessages(current,page.messages)))
    // Резервное обновление через HTTP каждые пять секунд.
    const timer = window.setInterval(() => { void refresh() }, 5000)
    return () => { unsubscribe(); controller.abort(); window.clearInterval(timer) }
  }, [refresh])

  // Отправляем сообщение и обновляем состояние интерфейса.
  async function send(text: string): Promise<boolean> {
    const controller = lifetime.current
    if (!controller || controller.signal.aborted || posting.current || closed || !ready) return false
    posting.current = true
    setSending(true)
    try {
      const message = await sendMessage(number, text, controller.signal)
      if (controller.signal.aborted) return false
      setMessages(current => mergeMessages(current, [message]))
      setError('')
      return true
    } catch (cause) {
      if (!controller.signal.aborted && !isCancelled(cause)) {
        if (cause instanceof ChatApiError && cause.status === 409) setClosed(true)
        setError(chatError(cause) + (cause instanceof ChatApiError ? '' : ' Перед повторной отправкой обновите переписку: сообщение могло сохраниться.'))
      }
      return false
    } finally {
      posting.current = false
      if (!controller.signal.aborted) setSending(false)
    }
  }

  return { messages, error, loading, ready, sending, closed, refresh, send }
}
