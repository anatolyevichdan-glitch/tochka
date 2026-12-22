// Страница работы с одноразовым токеном экстренной эскалации.
import { useState } from 'react'
import { PageHeading } from '../components/Common'
import '../components/forms.css'

export function EscalationPage(){
  const [token,setToken]=useState('')
  const [contact,setContact]=useState('')
  const [error,setError]=useState('')
  const [busy,setBusy]=useState(false)
  async function redeem(event:React.FormEvent){
    event.preventDefault();if(busy)return;setBusy(true);setError('')
    try{
      const r=await fetch('/api/escalations/redeem',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({token:token.trim()}),cache:'no-store',redirect:'error',credentials:'omit'})
      if(!r.ok)throw new Error();const result=await r.json();setContact(result.contact);setToken('')
    }catch{setError('Токен недоступен, истёк или уже использован.')}
    finally{setBusy(false)}
  }
  return <section className="wrap page narrow stack"><PageHeading title="Одноразовый доступ для эскалации">Только для получателя токена, переданного оператором.</PageHeading>
    {contact?<><p className="panel break-words whitespace-pre-wrap">{contact}</p><p>Контакт показан однократно. После обновления страницы восстановить его по этому токену нельзя.</p><button className="button secondary" onClick={()=>setContact('')}>Скрыть контакт</button></>:<form className="panel stack" onSubmit={e=>{void redeem(e)}}>
      <label className="field">Токен<input className="input" type="password" autoComplete="off" value={token} onChange={e=>setToken(e.target.value)} maxLength={64} minLength={64} required/></label>
      {error&&<p role="alert" className="error">{error}</p>}<button className="button" disabled={busy}>Погасить токен</button>
    </form>}
  </section>
}
