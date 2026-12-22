// Вспомогательные функции состояния чата: объединение сообщений и обработка ошибок.
import { ChatApiError, type ChatMessage } from './messages'

export function mergeMessages(current: ChatMessage[], incoming: ChatMessage[]): ChatMessage[] {
  const messages = new Map(current.map(message => [message.id, message]))
  for (const message of incoming) messages.set(message.id, message)
  return [...messages.values()].sort((left, right) => {
    const a = BigInt(left.sequence)
    const b = BigInt(right.sequence)
    return a < b ? -1 : a > b ? 1 : left.id.localeCompare(right.id)
  })
}

export function chatError(error: unknown): string {
  return error instanceof ChatApiError ? error.message : 'Не удалось связаться с сервером. Проверьте соединение.'
}

export function isCancelled(error: unknown): boolean {
  return error instanceof DOMException && error.name === 'AbortError'
}
