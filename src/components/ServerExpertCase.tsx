// Рабочая карточка серверного обращения специалиста: история, сообщения и действия по обращению.
import { useEffect, useRef, useState } from 'react'
import { staffRequest } from '../api/staff'
import type { MessagePage } from '../api/messages'
import type { StaffAppeal } from './ServerQueue'
import { ServerStaffRequests } from './ServerStaffRequests'
import { ServerAttachments } from './ServerAttachments'
import { subscribeChat } from '../api/live-chat'
import { mergeMessages } from '../api/chat-state'
import { serverStatuses } from '../data/server-labels'
import '../components/chat.css'

export function ServerExpertCase({appeal,onClose,canManage}:{appeal:StaffAppeal;onClose:()=>void;canManage:boolean}){
  const [page,setPage]=useState<MessagePage>({messages:[],nextCursor:'0',hasMore:false})
  const [text,setText]=useState('')
  const [kind,setKind]=useState('message')
  const [error,setError]=useState('')
  const [busy,setBusy]=useState(false)
  const [status,setStatus]=useState(appeal.status)
  const posting=useRef(false)
  const cursorRef=useRef('0')
  const reading=useRef(false)
  const path=`/appeals/${appeal.id}`
  async function load(signal?:AbortSignal){
    if(reading.current||signal?.aborted)return;reading.current=true
    try{
      let cursor=cursorRef.current;let more=true;let messages:MessagePage['messages']=[]
      while(more&&!signal?.aborted){const next=await staffRequest<MessagePage>(path+'/messages?after='+cursor,'GET',undefined,signal);if(next.hasMore&&next.nextCursor===cursor)throw new Error('Cursor did not advance');messages=mergeMessages(messages,next.messages);cursor=next.nextCursor;more=next.hasMore}
      if(!signal?.aborted){cursorRef.current=cursor;setPage(current=>({messages:mergeMessages(current.messages,messages),nextCursor:cursor,hasMore:false}));setError('')}
    }
    catch{if(!signal?.aborted)setError('Переписка недоступна.')}
    finally{reading.current=false}
  }
  useEffect(()=>{const c=new AbortController();void load(c.signal);const stop=subscribeChat('/api/staff'+path+'/ws','',next=>setPage(current=>({...next,messages:mergeMessages(current.messages,next.messages)})));const timer=window.setInterval(()=>{void load(c.signal)},5000);return()=>{window.clearInterval(timer);stop();c.abort()}},[appeal.id])
  async function send(event:React.FormEvent){
    event.preventDefault();if(posting.current||busy||!text.trim())return;posting.current=true
    setBusy(true)
    try{await staffRequest(path+'/messages','POST',{text,kind});setText('');await load()}
    catch(cause){setError(cause instanceof Error?cause.message:'Отправка не подтверждена. Обновите историю перед повтором.')}
    finally{posting.current=false;setBusy(false)}
  }
  async function change(next:'active'|'closed'){
    if(busy)return
    if(next==='closed'&&!window.confirm('Завершить обращение? Отправка новых сообщений станет недоступна.'))return
    setBusy(true)
    try{await staffRequest(path+'/status','PATCH',{status:next});setStatus(next);setError('')}
    catch(cause){setError(cause instanceof Error?cause.message:'Изменение не выполнено.')}
    finally{setBusy(false)}
  }
  return <article className="panel stack">
    <button className="button secondary" onClick={onClose}>К списку обращений</button>
    <p className="whitespace-pre-wrap break-words">{appeal.description}</p><p>Статус: {serverStatuses[status]}</p>
    <ServerAttachments appealId={appeal.id}/>
    {error&&<p className="error" role="alert">{error}</p>}
    <div className="actions"><button className="button secondary" onClick={()=>{void load()}}>Обновить переписку</button>
      {canManage&&<><button className="button secondary" disabled={busy||status==='closed'} onClick={()=>{void change('active')}}>Взять в работу</button>
      <button className="button secondary" disabled={busy||status==='closed'} onClick={()=>{void change('closed')}}>Завершить обращение</button></>}</div>
    <div className="chat-log" role="log" aria-label="Переписка с заявителем">{page.messages.map(m=><article className={'bubble'+(m.author==='expert'?' own':'')} key={m.id}>
      <time dateTime={m.createdAt}>{new Date(m.createdAt).toLocaleString('ru-RU')}</time><strong>{m.author==='user'?'Заявитель':'Специалист'}</strong><p>{m.text}</p>{m.kind==='recommendation'&&<span>Рекомендация</span>}
    </article>)}</div>
    {page.hasMore&&<button className="button secondary" onClick={()=>{void staffRequest<MessagePage>(path+'/messages?after='+page.nextCursor).then(next=>setPage(current=>({...next,messages:[...current.messages,...next.messages]}))).catch(()=>setError('Не удалось загрузить сообщения.'))}}>Следующие сообщения</button>}
    {status!=='closed'&&<form className="stack" onSubmit={e=>{void send(e)}}>
      <label className="field">Тип ответа<select className="input" value={kind} onChange={e=>setKind(e.target.value)}><option value="message">Сообщение</option><option value="recommendation">Рекомендация</option></select></label>
      <label className="field">Ответ<textarea className="input" rows={4} maxLength={2500} value={text} onChange={e=>setText(e.target.value)} disabled={busy}/></label>
      <button className="button" disabled={busy||!text.trim()}>Отправить</button>
    </form>}
    {canManage&&status!=='closed'&&<ServerStaffRequests appealId={appeal.id} currentExpertId={appeal.expertId}/>}
  </article>
}
