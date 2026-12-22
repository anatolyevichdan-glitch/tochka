// Интерфейс получения одноразового токена экстренной эскалации.
import { useEffect, useState } from 'react'
import { staffRequest } from '../api/staff'

export function ServerEscalationIssue({id}:{id:string}){
  const [token,setToken]=useState('')
  const [error,setError]=useState('')
  const [busy,setBusy]=useState(false)
  const [copied,setCopied]=useState('')
  useEffect(()=>{if(!token)return;const timer=window.setTimeout(()=>{setToken('');setCopied('');setError('Срок токена истёк. При необходимости создайте новый.')},15*60*1000);return()=>window.clearTimeout(timer)},[token])
  async function copy(){try{await navigator.clipboard.writeText(token);setCopied('Токен скопирован.')}catch{setCopied('Выделите токен и скопируйте вручную.')}}
  async function issue(){
    if(busy)return;setBusy(true)
    try{const result=await staffRequest<{token:string}>(`/appeals/${id}/escalation`,'POST',{});setToken(result.token);setError('')}
    catch{setError('Эскалация недоступна. Нужны срочный приоритет, контакт с согласием и отсутствие действующего токена.')}
    finally{setBusy(false)}
  }
  return <div className="stack">
    <button className="button secondary" disabled={busy||!!token} onClick={()=>{void issue()}}>Создать одноразовый токен эскалации</button>
    {error&&<p role="alert" className="error">{error}</p>}
    {token&&<><code className="break-all select-all">{token}</code><button className="button secondary self-start" onClick={()=>{void copy()}}>Скопировать токен</button><p role="status">{copied}</p><p>Токен действует 15 минут и погашается один раз на странице /escalation. Передача токена выполняется вручную уполномоченному получателю; уведомление службы автоматически не отправляется.</p></>}
  </div>
}
