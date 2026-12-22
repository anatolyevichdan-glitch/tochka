// Запросы к серверу для создания и проверки обращений.
// Соответствие серверных кодов категорий русским названиям.
export const serverCategories = {
  anxiety: 'Тревога и стресс', conflict: 'Конфликты', bullying: 'Буллинг',
  family: 'Семейные проблемы', safety: 'Угроза безопасности', other: 'Другое',
} as const

export type ServerCategory = keyof typeof serverCategories
// Тип данных обращения, который возвращает API.
export interface ServerAppeal {
  id: string
  category: ServerCategory
  description: string
  status: 'new' | 'waiting' | 'active' | 'closed'
  priority: 'urgent' | 'normal' | 'low'
  createdAt: string
}
export interface CreatedAppeal { appeal: ServerAppeal; trackingNumber: string }

export async function appealRequest<T>(path: string, body: unknown, signal?: AbortSignal): Promise<T> {
  // Отправляем HTTP POST с данными в JSON.
  const response = await fetch('/api/appeals' + path, {
    method: 'POST', headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify(body), cache: 'no-store', credentials: 'omit', redirect: 'error', signal,
  })
  // Преобразуем HTTP-ошибки в понятные сообщения.
  if (!response.ok) {
    const message = response.status === 404 ? 'Обращение не найдено.'
      : response.status === 400 ? 'Проверьте введённые данные.' : 'Сервис временно недоступен.'
    throw new Error(message)
  }
  return response.json() as Promise<T>
}

// Формируем данные нового обращения и вызываем API.
export function createAppeal(category: ServerCategory, description: string, signal?: AbortSignal, previousTracking?:string) {
  return appealRequest<CreatedAppeal>('', { category, description: description.trim(), ...(previousTracking?{previousTracking:previousTracking.trim().toUpperCase()}: {}) }, signal)
}

// Передаём секретный номер для поиска обращения.
export function checkAppeal(trackingNumber: string, signal?: AbortSignal) {
  return appealRequest<ServerAppeal>('/check', { trackingNumber: trackingNumber.trim().toUpperCase() }, signal)
}
