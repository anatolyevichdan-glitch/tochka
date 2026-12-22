// Интерфейс запросов на передачу обращения или подключение коллеги.
import { useEffect, useState } from 'react'
import { staffRequest, type StaffEmployee } from '../api/staff'
import { serverRoles } from '../data/server-labels'

type Request={id:string;appealId:string;targetId:string;kind:string}
export function ServerStaffRequests({appealId,currentExpertId}:{appealId?:string;currentExpertId?:string}){
  const [requests,setRequests]=useState<Request[]>([])
  const [experts,setExperts]=useState<StaffEmployee[]>([])
  const [targetId,setTargetId]=useState('')
  const [kind,setKind]=useState('transfer')
  const [feedback,setFeedback]=useState('')
  const [busy,setBusy]=useState(false)
  async function load(){
    try{setExperts(await staffRequest<StaffEmployee[]>('/experts'));if(!appealId)setRequests(await staffRequest<Request[]>('/requests'))}
    catch{setFeedback('Не удалось загрузить запросы.')}
  }
  useEffect(()=>{void load()},[appealId])
  async function send(id?:string,approve?:boolean){
    if(busy)return;setBusy(true);setFeedback('')
    try{
      if(id)await staffRequest('/requests/'+id,'PATCH',{approve})
      else await staffRequest('/appeals/'+appealId+'/requests','POST',{targetId,kind})
      setFeedback('Запрос сохранён.');await load()
    }catch(cause){setFeedback(cause instanceof Error?cause.message:'Запрос не выполнен.')}
    finally{setBusy(false)}
  }
  return <section className="panel stack">
    <h2 className="text-xl">Передача обращения и привлечение коллеги</h2>
    <button className="button secondary self-start" onClick={()=>{void load()}}>Обновить запросы</button>
    {feedback&&<p role="status">{feedback}</p>}
    {appealId?<>
      <label className="field">Действие<select className="input" value={kind} onChange={e=>setKind(e.target.value)}><option value="transfer">Передать обращение</option><option value="colleague">Привлечь коллегу</option></select></label>
      <label className="field">Специалист<select className="input" value={targetId} onChange={e=>setTargetId(e.target.value)}><option value="">Выберите специалиста</option>{experts.filter(e=>e.id!==currentExpertId).map(e=><option key={e.id} value={e.id}>{e.name} · {serverRoles[e.role]}</option>)}</select></label>
      <button className="button" disabled={busy||!targetId} onClick={()=>{void send()}}>Отправить запрос оператору</button>
    </>:requests.map(q=><article className="stack" key={q.id}><p>{q.kind==='transfer'?'Передача':'Коллега'} · {q.appealId} · {experts.find(e=>e.id===q.targetId)?.name??'Специалист недоступен'}</p><div className="actions">
      <button className="button" disabled={busy} onClick={()=>{void send(q.id,true)}}>Одобрить</button><button className="button secondary" disabled={busy} onClick={()=>{void send(q.id,false)}}>Отклонить</button>
    </div></article>)}
  </section>
}
