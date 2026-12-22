// Очередь серверных обращений, фильтры, выбор и назначение специалиста.
import { useCallback, useEffect, useRef, useState } from 'react'
import { staffRequest, type StaffEmployee } from '../api/staff'
import { serverCategories, type ServerAppeal } from '../api/appeals'
import { ServerStaffRequests } from './ServerStaffRequests'
import { ServerEscalationIssue } from './ServerEscalationIssue'
import { serverRoles,serverStatuses,serverPriorities } from '../data/server-labels'

export type StaffAppeal = ServerAppeal & { expertId: string; preferredExpertId:string; suggestedCategory:keyof typeof serverCategories; crisisHint:boolean }
type Expert = StaffEmployee & { workload:number }
export function ServerQueue({ employee, onSelect }: { employee:StaffEmployee; onSelect:(appeal:StaffAppeal)=>void }){
  const [appeals,setAppeals]=useState<StaffAppeal[]>([])
  const [experts,setExperts]=useState<Expert[]>([])
  const [query,setQuery]=useState('')
  const [error,setError]=useState('')
  const [busy,setBusy]=useState(false)
  const [status,setStatus]=useState('')
  const [category,setCategory]=useState('')
  const [priority,setPriority]=useState('')
  const [participation,setParticipation]=useState('')
  const [more,setMore]=useState(false)
  const loadedCount=useRef(0)
  const [loading,setLoading]=useState(true)
  const [expertError,setExpertError]=useState('')
  const lifetime=useRef<AbortController|null>(null)
  const reading=useRef<{signal?:AbortSignal}|null>(null)
  const expertsReading=useRef<AbortSignal|null>(null)
  // Очередь обращений загружается независимо от списка специалистов.
  const load=useCallback(async(signal?:AbortSignal,offset=0)=>{
    signal=signal??lifetime.current?.signal
    if(signal?.aborted||(reading.current&&!reading.current.signal?.aborted))return
    const request={signal}
    reading.current=request
    setLoading(true)
    try{
      let queue:StaffAppeal[]=[];let batch:StaffAppeal[]=[]
      const target=offset?500:Math.max(500,loadedCount.current)
      do{batch=await staffRequest<StaffAppeal[]>('/appeals?offset='+(offset+queue.length),'GET',undefined,signal);queue.push(...batch)}while(batch.length===500&&queue.length<target&&!signal?.aborted)
      if(signal?.aborted)return
      loadedCount.current=offset+queue.length
      setAppeals(current=>offset?[...new Map([...current,...queue].map(a=>[a.id,a])).values()]:queue);setMore(batch.length===500);setError('')
    }catch{if(!signal?.aborted)setError('Не удалось загрузить очередь. Обновите список.')}
    finally{if(reading.current===request){reading.current=null;if(!signal?.aborted)setLoading(false)}}
  },[])
  const loadExperts=useCallback(async(signal:AbortSignal)=>{
    if(signal.aborted||(expertsReading.current&&!expertsReading.current.aborted))return
    expertsReading.current=signal
    try{
      const people=await staffRequest<Expert[]>('/experts','GET',undefined,signal)
      if(!signal.aborted){setExperts(people);setExpertError('')}
    }catch{if(!signal.aborted)setExpertError('Список специалистов недоступен. Очередь обращений продолжает работать.')}
    finally{if(expertsReading.current===signal)expertsReading.current=null}
  },[])
  useEffect(()=>{
    const c=new AbortController();lifetime.current=c
    const refresh=()=>{void load(c.signal);void loadExperts(c.signal)}
    refresh()
    window.addEventListener('focus',refresh)
    const timer=window.setInterval(refresh,5000)
    return()=>{window.removeEventListener('focus',refresh);window.clearInterval(timer);c.abort();if(lifetime.current===c)lifetime.current=null}
  },[load,loadExperts])
  async function assign(event:React.FormEvent<HTMLFormElement>,id:string){
    event.preventDefault();if(busy)return
    const data=new FormData(event.currentTarget)
    setBusy(true)
    try{await staffRequest(`/appeals/${id}/routing`,'PATCH',{expertId:data.get('expertId'),priority:data.get('priority')});await load()}
    catch(cause){setError(cause instanceof Error?cause.message:'Назначение не выполнено.')}
    finally{setBusy(false)}
  }
  const visible=appeals.filter(a=>(!participation||(participation==='owner'?a.expertId===employee.id:a.expertId!==employee.id))&&(!status||a.status===status)&&(!category||a.category===category)&&(!priority||a.priority===priority)&&(a.id+' '+serverCategories[a.category]+' '+serverStatuses[a.status]+' '+serverPriorities[a.priority]).toLowerCase().includes(query.trim().toLowerCase()))
  return <div className="stack">
    <div className="actions"><button className="button secondary" onClick={()=>{void load();if(lifetime.current)void loadExperts(lifetime.current.signal)}}>Обновить очередь</button><span role="status">Загружено обращений: {appeals.length}</span>{more&&<button className="button secondary" onClick={()=>{void load(undefined,appeals.length)}}>Загрузить ещё</button>}</div>
    <label className="field">Поиск по категории, статусу или номеру карточки<input className="input" value={query} onChange={e=>setQuery(e.target.value)}/></label>
    <div className="grid gap-3 sm:grid-cols-3">
      <label className="field">Статус<select className="input" value={status} onChange={e=>setStatus(e.target.value)}><option value="">Все</option>{Object.entries(serverStatuses).map(([v,l])=><option key={v} value={v}>{l}</option>)}</select></label>
      <label className="field">Категория<select className="input" value={category} onChange={e=>setCategory(e.target.value)}><option value="">Все</option>{Object.entries(serverCategories).map(([v,l])=><option key={v} value={v}>{l}</option>)}</select></label>
      <label className="field">Приоритет<select className="input" value={priority} onChange={e=>setPriority(e.target.value)}><option value="">Все</option>{Object.entries(serverPriorities).map(([v,l])=><option key={v} value={v}>{l}</option>)}</select></label>
    </div>
    {employee.role!=='operator'&&<label className="field">Участие<select className="input" value={participation} onChange={e=>setParticipation(e.target.value)}><option value="">Все доступные</option><option value="owner">Назначенные мне</option><option value="colleague">Участие коллегой</option></select></label>}
    {error&&<p className="error" role="alert">{error}</p>}
    <p role="status">Новых в загруженной очереди: {appeals.filter(a=>a.status==='new').length}. По текущим фильтрам: {visible.length}</p>
    {!!appeals.length&&!visible.length&&<p>По этим фильтрам обращений нет.</p>}
    <button className="button secondary self-start" onClick={()=>{setQuery('');setStatus('');setCategory('');setPriority('');setParticipation('')}}>Сбросить фильтры</button>
    {loading&&!appeals.length&&<p role="status">Загружаем обращения...</p>}
    {!loading&&!error&&!appeals.length&&<p>Доступных обращений нет.</p>}
    {expertError&&<p className="error" role="alert">{expertError}</p>}
    {employee.role==='operator'&&<ServerStaffRequests/>}
    {visible.map(a=><article className="panel stack" key={a.id+':'+a.expertId+':'+a.priority}>
      <h2 className="text-xl">{serverCategories[a.category]}</h2> <time dateTime={a.createdAt}>Получено: {new Date(a.createdAt).toLocaleString("ru-RU")}</time>
      <code className="break-all">{a.id}</code>
      <p>Статус: {serverStatuses[a.status]} · Приоритет: {serverPriorities[a.priority]}</p>
      {employee.role==='operator'&&a.preferredExpertId&&<p>Предпочтительный специалист: {experts.find(e=>e.id===a.preferredExpertId)?.name??'Недоступен'}</p>}
      {employee.role==='operator'&&<p className="subtle">Рекомендация классификатора: {serverCategories[a.suggestedCategory]??'Другое'}{a.crisisHint?' · обнаружены кризисные фразы':''}. Решение принимает оператор.</p>}
      {employee.role==='operator'?<form className="stack" onSubmit={e=>{void assign(e,a.id)}}>
        <label className="field">Специалист<select name="expertId" className="input" defaultValue={a.expertId} required>
          <option value="">Выберите специалиста</option>{experts.map(e=><option value={e.id} key={e.id}>{e.name} · {serverRoles[e.role]} · в работе: {e.workload}</option>)}
        </select></label>
        <label className="field">Приоритет<select name="priority" className="input" defaultValue={a.priority}><option value="urgent">Срочно</option><option value="normal">Обычное</option><option value="low">Не срочно</option></select></label>
        <button className="button" disabled={busy||a.status==='closed'}>Назначить</button>
      </form>:<button className="button" onClick={()=>onSelect(a)}>Открыть обращение</button>}
      {employee.role==='operator'&&a.status!=='closed'&&<ServerEscalationIssue id={a.id}/>}
    </article>)}
  </div>
}
