// Проверка серверного обращения по секретному трек-номеру через API.
import { useEffect, useRef, useState } from 'react'
import { normalizeTracking, handoffTracking } from '../api/tracking'
import { Link } from 'react-router-dom'
import { checkAppeal, serverCategories, type ServerAppeal } from '../api/appeals'
import { PageHeading } from '../components/Common'
import '../components/forms.css'

const statuses = { new: 'Новое', waiting: 'Ожидает специалиста', active: 'В работе', closed: 'Завершено' }

export function ServerCheckAppealPage() {
  const [number, setNumber] = useState('')
  const [appeal, setAppeal] = useState<ServerAppeal | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const request = useRef<AbortController | null>(null)
  useEffect(() => () => request.current?.abort(), [])

  async function check() {
    request.current?.abort()
    setAppeal(null)
    const value = normalizeTracking(number)
    if (!value) { setError('Введите полный серверный номер обращения.'); return }
    const controller = new AbortController()
    request.current = controller
    setBusy(true)
    setError('')
    try {
      const found = await checkAppeal(value, controller.signal)
      if (!controller.signal.aborted) setAppeal(found)
    } catch (cause) {
      if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : 'Сервис недоступен.')
    } finally { if (!controller.signal.aborted) setBusy(false) }
  }

  return <section className="wrap page narrow stack">
    <PageHeading title="Проверить серверное обращение">Номер не сохраняется в адресной строке или памяти браузера после обновления страницы.</PageHeading>
    <form className="panel stack" onSubmit={event => { event.preventDefault(); void check() }}>
      <label className="field">Номер обращения<input className="input font-mono" type="password" autoComplete="off" maxLength={68} value={number}
        onChange={event => { request.current?.abort(); setBusy(false); setNumber(event.target.value); setAppeal(null); setError('') }}/></label>
      {error && <p role="alert" className="error">{error}</p>}
      <button className="button" type="submit" disabled={busy}>{busy ? 'Проверяем…' : 'Проверить'}</button>
    </form>
    {appeal && <article className="panel stack" aria-label="Состояние серверного обращения">
      <h2 className="text-xl">{serverCategories[appeal.category]}</h2>
      <p role="status">{statuses[appeal.status]}</p>
      <p>Создано {new Date(appeal.createdAt).toLocaleString('ru-RU')}</p>
      <p className="whitespace-pre-wrap break-words">{appeal.description}</p>
      <Link className="button" to="/appeal/chat" onClick={()=>handoffTracking(number)}>Открыть переписку</Link>
    </article>}
    <Link className="text-link" to="/appeal/server/new">Создать серверное обращение</Link>
    <Link className="text-link" to="/appeal/check">Учебные обращения этого браузера</Link>
  </section>
}
