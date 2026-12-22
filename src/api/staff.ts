// Клиентский API кабинета сотрудников: запросы с серверной сессией и обработка ошибок.
export interface StaffEmployee { id: string; name: string; role: string }
export type ManagedEmployee=StaffEmployee&{username:string;active:boolean}
export class StaffError extends Error {
  constructor(public readonly status: number, message: string) { super(message) }
}
export async function staffRequest<T>(path: string, method = 'GET', body?: unknown, signal?: AbortSignal): Promise<T> {
  const response = await fetch('/api/staff' + path, {
    method, body: body === undefined ? undefined : JSON.stringify(body),
    signal:method==='GET'?AbortSignal.any([...(signal?[signal]:[]),AbortSignal.timeout(15000)]):signal,
    credentials: 'same-origin', cache: 'no-store', redirect: 'error',
    headers: { 'Content-Type': 'application/json', 'X-Otklik-Request': '1' },
  })
  if(response.status===401&&path!=='/login'&&path!=='/me'&&typeof window!=='undefined')window.dispatchEvent(new Event('otklik:session-expired'))
  if (!response.ok) {
    const messages: Record<number,string> = { 401:'Войдите в кабинет или проверьте учётные данные.',403:'Недостаточно прав.',404:'Обращение недоступно.',409:'Данные изменились. Обновите страницу.',429:'Повторите попытку позже.' }
    throw new StaffError(response.status,messages[response.status] ?? 'Не удалось выполнить запрос.')
  }
  return response.json() as Promise<T>
}
