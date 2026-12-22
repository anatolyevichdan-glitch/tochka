// Серверная страница переписки: ввод трек-номера и открытие доступного чата.
import { useEffect, useState } from 'react'
import { normalizeTracking, takeTracking } from '../api/tracking'
import { Link } from 'react-router-dom'
import { PageHeading, useTone } from '../components/Common'
import { ServerChat } from '../components/ServerChat'
import { ServerAttachments } from '../components/ServerAttachments'
import { ServerEscalationContact } from '../components/ServerEscalationContact'
import '../components/forms.css'

export function ServerChatPage() {
  const say=useTone()
  const [input, setInput] = useState('')
  const [number, setNumber] = useState('')
  const [error, setError] = useState('')

  useEffect(()=>{const value=takeTracking();if(value)setNumber(value)},[])

  function open() {
    const value = normalizeTracking(input)
    if (!value) {
      setError('Введите полный серверный номер: OTK- и 64 символа после тире.')
      return
    }
    setNumber(value)
    setInput('')
    setError('')
  }

  return <section className="wrap page max-w-[54rem] stack">
    <PageHeading title="Переписка по номеру обращения">{say('Введите номер обращения, созданного на сервере.','Введи номер обращения, созданного на сервере.')}</PageHeading>
    <p className="subtle">Переписка сохраняется на сервере. Автоматические учебные ответы здесь не создаются; ответ отправляет сотрудник из серверного кабинета. Используйте только вымышленные ситуации.</p>
    {number ? <>
      <button className="button secondary self-start" type="button" onClick={() => setNumber('')}>Выйти из переписки</button>
      <ServerChat key={number} number={number}/>
      <ServerAttachments key={'files-'+number} number={number}/>
      <ServerEscalationContact number={number}/>
    </> : <form className="panel stack" onSubmit={event => { event.preventDefault(); open() }}>
      <label className="field" htmlFor="server-number">Номер обращения</label>
      <input id="server-number" className="input font-mono" type="password" value={input} autoComplete="off"
        spellCheck={false} maxLength={68} aria-invalid={Boolean(error)} aria-describedby="server-number-hint"
        onChange={event => { setInput(event.target.value); setError('') }}/>
      <p className="subtle" id="server-number-hint">Номер даёт доступ к переписке. Он хранится только до выхода или обновления страницы.</p>
      {error && <p className="error" role="alert">{error}</p>}
      <button className="button self-start" type="submit">Открыть переписку</button>
    </form>}
    <Link className="text-link" to="/appeal/check">Вернуться к учебным обращениям</Link>
    <Link className="text-link" to="/help">Памятки и экстренная помощь</Link>
  </section>
}
