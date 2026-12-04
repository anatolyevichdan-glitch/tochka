export interface ChatMessage {
  id: string
  text: string
  author: 'user' | 'expert'
  kind: 'message' | 'recommendation'
  createdAt: string
  sequence: string
}

export interface MessagePage {
  messages: ChatMessage[]
  nextCursor: string
  hasMore: boolean
}

export class ChatApiError extends Error {
  constructor(public readonly status: number, message: string) {
    super(message)
    this.name = 'ChatApiError'
  }
}

const endpoint = '/api/appeals/messages'

async function request<T>(number: string, options: RequestInit, query = ''): Promise<T> {
  const response = await fetch(endpoint + query, {
    ...options,
    cache: 'no-store',
    credentials: 'omit',
    redirect: 'error',
    headers: {
      Accept: 'application/json',
      'Content-Type': 'application/json',
      Authorization: `Bearer ${number.trim()}`,
    },
  })
  if (!response.ok) {
    const messages: Record<number, string> = {
      400: 'Проверьте текст сообщения и курсор.',
      401: 'Укажите номер обращения.',
      404: 'Обращение не найдено.',
      409: 'Обращение завершено. Новые сообщения недоступны.',
    }
    throw new ChatApiError(response.status, messages[response.status] ?? 'Сервис временно недоступен.')
  }
  return response.json() as Promise<T>
}

export function readMessages(number: string, after = '0', signal?: AbortSignal): Promise<MessagePage> {
  if (!/^\d+$/.test(after) || BigInt(after) > 9223372036854775807n) {
    return Promise.reject(new ChatApiError(400, 'Некорректный курсор.'))
  }
  return request(number, { method: 'GET', signal }, `?after=${encodeURIComponent(after)}`)
}

export function sendMessage(number: string, text: string, signal?: AbortSignal): Promise<ChatMessage> {
  return request(number, {
    method: 'POST',
    body: JSON.stringify({ text }),
    signal,
  })
}
