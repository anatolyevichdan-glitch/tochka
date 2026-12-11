import { useState } from 'react'
import { staffRequest } from '../api/staff'
import type { ManagedEmployee } from '../api/staff'
import { serverRoles } from '../data/server-labels'

export function ServerEmployeeEditor({employee,onSaved,onCancel}:{employee:ManagedEmployee|null;onSaved:()=>void;onCancel:()=>void}){
  const [name,setName]=useState(employee?.name??'')
  const [username,setUsername]=useState(employee?.username??'')
  const [role,setRole]=useState(employee?.role??'operator')
  const [active,setActive]=useState(employee?.active??true)
  const [password,setPassword]=useState('')
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  async function save(event:React.FormEvent){
    event.preventDefault();if(busy)return;setBusy(true)
    try{await staffRequest('/employees'+(employee?'/'+employee.id:''),employee?'PATCH':'POST',{name,username,role,active,password});setPassword('');onSaved()}
    catch(cause){setError(cause instanceof Error?cause.message:'Изменения не сохранены.')}
    finally{setBusy(false)}
  }
  return <form className="panel stack" onSubmit={e=>{void save(e)}}>
    <label className="field">Имя сотрудника<input className="input" required minLength={2} maxLength={100} value={name} onChange={e=>setName(e.target.value)}/></label>
    <label className="field">Логин<input className="input" required minLength={3} maxLength={80} value={username} onChange={e=>setUsername(e.target.value)}/></label>
    <label className="field">Роль<select className="input" value={role} onChange={e=>setRole(e.target.value)}>{Object.entries(serverRoles).map(([r,label])=><option key={r} value={r}>{label}</option>)}</select></label>
    {!employee&&<label className="field">Начальный пароль<input className="input" type="password" autoComplete="new-password" required minLength={12} maxLength={256} value={password} onChange={e=>setPassword(e.target.value)}/></label>}
    <label className="checkbox"><input type="checkbox" checked={active} onChange={e=>setActive(e.target.checked)}/>Активная учётная запись</label>
    {error&&<p className="error" role="alert">{error}</p>}
    <div className="actions"><button className="button" disabled={busy}>Сохранить</button><button className="button secondary" type="button" disabled={busy} onClick={onCancel}>Отмена</button></div>
  </form>
}
