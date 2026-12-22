// Форма добровольной передачи контактных данных для экстренной эскалации.
import { useState } from 'react'

export function ServerEscalationContact({number}:{number:string}){
  const [contact,setContact]=useState('')
  const [consent,setConsent]=useState(false)
  const [busy,setBusy]=useState(false)
  const [feedback,setFeedback]=useState('')
  async function save(event:React.FormEvent){
    event.preventDefault();if(busy||!consent)return;setBusy(true)
    try{
      const r=await fetch('/api/appeals/escalation-contact',{method:'POST',headers:{'Content-Type':'application/json',Authorization:'Bearer '+number},body:JSON.stringify({contact,consent}),cache:'no-store',redirect:'error',credentials:'omit'})
      if(!r.ok)throw new Error();setContact('');setConsent(false);setFeedback('Контакт сохранён в зашифрованном виде. Сам по себе он не вызывает экстренную службу.')
    }catch{setFeedback('Контакт не сохранён. Эскалация может быть недоступна или уже оформлена.')}
    finally{setBusy(false)}
  }
  return <details className="panel stack"><summary>Контакт для кризисной эскалации (необязательно)</summary>
    <p>При непосредственной опасности звоните 112. Эта форма не вызывает экстренную службу. В учебном проекте указывайте только вымышленные данные.</p>
    <form className="stack" onSubmit={e=>{void save(e)}}>
      <label className="field">Способ связи<input className="input" maxLength={1000} minLength={3} required value={contact} onChange={e=>setContact(e.target.value)} autoComplete="off"/></label>
      <label className="checkbox"><input type="checkbox" checked={consent} onChange={e=>setConsent(e.target.checked)}/>Разрешаю передать этот контакт реагирующей службе по одноразовому токену</label>
      <button className="button" disabled={!consent||busy}>Сохранить контакт</button>
    </form>{feedback&&<p role="status">{feedback}</p>}
  </details>
}
