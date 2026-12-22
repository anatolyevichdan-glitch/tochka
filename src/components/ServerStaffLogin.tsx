// Форма настоящего входа сотрудника по логину и паролю через серверный API.
import { useRef, useState } from 'react'
import { staffRequest, type StaffEmployee } from '../api/staff'

export function ServerStaffLogin({ onLogin }: { onLogin: (employee: StaffEmployee) => void }) {
  const [username,setUsername]=useState('')
  const [password,setPassword]=useState('')
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const pending=useRef(false)
  async function login(){
    if(pending.current)return
    pending.current=true;setBusy(true);setError('')
    try { onLogin(await staffRequest<StaffEmployee>('/login','POST',{username,password}));setPassword('') }
    catch(cause){setError(cause instanceof Error ? cause.message : 'Сервис недоступен.')}
    finally{pending.current=false;setBusy(false)}
  }
  return <form className="panel stack" onSubmit={event=>{event.preventDefault();void login()}}>
    <label className="field">Логин<input className="input" autoComplete="username" value={username} maxLength={80} required onChange={event=>setUsername(event.target.value)}/></label>
    <label className="field">Пароль<input className="input" type="password" autoComplete="current-password" value={password} maxLength={256} required onChange={event=>setPassword(event.target.value)}/></label>
    {error&&<p className="error" role="alert">{error}</p>}
    <button className="button" disabled={busy} type="submit">{busy?'Входим…':'Войти'}</button>
  </form>
}
