import { useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { createAppeal, serverCategories, type CreatedAppeal, type ServerCategory } from '../api/appeals'
import { PageHeading } from '../components/Common'
import '../components/forms.css'

export function ServerNewAppealPage() {
  const [category, setCategory] = useState<ServerCategory>('anxiety')
  const [description, setDescription] = useState('')
  const [consent, setConsent] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [created, setCreated] = useState<CreatedAppeal | null>(null)
  const [copied, setCopied] = useState('')
  const pending = useRef(false)

  async function submit() {
    if (pending.current) return
    if (!consent || [...description.trim()].length < 10) {
      setError('Добавьте описание от 10 символов и подтвердите использование тестовых данных.')
      return
    }
    pending.current = true
    setBusy(true)
    setError('')
    try { setCreated(await createAppeal(category, description)) }
    catch { setError('Не удалось подтвердить создание обращения. Оно могло сохраниться на сервере. Автоматическая повторная отправка не выполняется.') }
    finally { pending.current = false; setBusy(false) }
  }

  async function copy() {
    if (!created) return
    try { await navigator.clipboard.writeText(created.trackingNumber); setCopied('Номер скопирован.') }
    catch { setCopied('Не удалось скопировать. Выделите номер и скопируйте вручную.') }
  }

  return <section className="wrap page narrow stack">
    <PageHeading title={created ? 'Обращение сохранено' : 'Создать серверное обращение'}>
      Используйте вымышленную ситуацию. Подключение специалистов ещё разрабатывается.
    </PageHeading>
    {created ? <div className="panel stack">
      <h2 className="text-xl">Сохраните номер обращения</h2>
      <code className="break-all select-all">{created.trackingNumber}</code>
      <p>Номер даёт доступ к статусу и переписке. После обновления страницы он больше не будет показан.</p>
      <button className="button secondary" type="button" onClick={() => { void copy() }}>Скопировать номер</button>
      <p role="status">{copied}</p>
      <Link className="button" to="/appeal/server/check">Проверить статус</Link>
      <Link className="text-link" to="/appeal/chat">Открыть переписку</Link>
    </div> : <form className="panel stack" onSubmit={event => { event.preventDefault(); void submit() }}>
      <fieldset disabled={busy} className="stack">
        <label className="field">Тема<select className="input" value={category} onChange={event => setCategory(event.target.value as ServerCategory)}>
          {Object.entries(serverCategories).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
        </select></label>
        {category === 'safety' && <p role="status">При непосредственной угрозе жизни звоните 112. Этот учебный сервис не оказывает экстренную помощь.</p>}
        <label className="field">Описание<textarea className="input" rows={6} maxLength={2500} value={description} onChange={event => setDescription(event.target.value)}/></label>
        <p className="subtle">От 10 до 2500 символов. Вложения пока недоступны.</p>
        <label className="checkbox"><input type="checkbox" checked={consent} onChange={event => setConsent(event.target.checked)}/>Я использую только вымышленные сведения</label>
        {error && <p role="alert" className="error">{error}</p>}
        <button className="button" type="submit">{busy ? 'Отправляем…' : 'Создать обращение'}</button>
      </fieldset>
    </form>}
    <Link className="text-link" to="/help">Памятки и экстренная помощь</Link>
  </section>
}
