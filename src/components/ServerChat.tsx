// Интерфейс серверного чата, связанный с хуком useServerChat.
import { useEffect, useRef, useState } from 'react'
import { useServerChat } from '../hooks/useServerChat'
import './chat.css'

export function ServerChat({ number }: { number: string }) {
  const chat = useServerChat(number)
  const [text, setText] = useState('')
  const log = useRef<HTMLDivElement>(null)
  const latest = chat.messages.at(-1)?.id
  useEffect(() => {
    if (log.current) log.current.scrollTop = log.current.scrollHeight
  }, [latest])

  async function submit() {
    const draft = text.trim()
    if (!draft || chat.sending) return
    if (await chat.send(draft)) setText('')
  }

  return <div className="chat">
    <div className="chat-log" role="log" aria-label="Серверная переписка" aria-busy={chat.loading} tabIndex={0} ref={log}>
      {chat.loading && <p role="status">Загружаем переписку…</p>}
      {!chat.loading && !chat.messages.length && <p className="chat-empty">Переписка пока пуста</p>}
      {chat.messages.map(message => <article key={message.id} className={'bubble' + (message.author === 'user' ? ' own' : '')}>
        <div className="bubble-meta">
          <strong>{message.author === 'user' ? 'Вы' : 'Специалист'}</strong>
          <time dateTime={message.createdAt}>{new Date(message.createdAt).toLocaleString('ru-RU')}</time>
        </div>
        {message.kind === 'recommendation' && <span className="chip">Рекомендация</span>}
        <p>{message.text}</p>
      </article>)}
    </div>
    <div className="chat-footer stack">
      {chat.error && <p className="error" role="alert">{chat.error}</p>}
      <button className="button secondary" type="button" onClick={() => { void chat.refresh() }}>Обновить переписку</button>
      {chat.closed ? <p role="status">Обращение завершено. История доступна для просмотра.</p> : <form className="stack" onSubmit={event => { event.preventDefault(); void submit() }}>
        <label className="field">Сообщение
          <textarea className="input" rows={3} maxLength={2500} value={text} disabled={chat.sending}
            onChange={event => setText(event.target.value)} placeholder="Напишите сообщение…"
            onKeyDown={event => {
              if (event.key !== 'Enter' || event.shiftKey || event.nativeEvent.isComposing) return
              event.preventDefault()
              void submit()
            }}/>
        </label>
        <button className="button" type="submit" disabled={!chat.ready || chat.sending || !text.trim()}>
          {chat.sending ? 'Отправляем…' : 'Отправить'}
        </button>
        <p className="subtle">Enter отправляет сообщение. Shift + Enter переносит строку.</p>
      </form>}
    </div>
  </div>
}
