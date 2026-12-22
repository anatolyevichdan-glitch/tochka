// Серверный кабинет сотрудников с проверкой сессии и разделением интерфейса по ролям.
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { staffRequest, type StaffEmployee } from '../api/staff'
import { PageHeading } from '../components/Common'
import { ServerStaffLogin } from '../components/ServerStaffLogin'
import { ServerQueue, type StaffAppeal } from '../components/ServerQueue'
import { ServerExpertCase } from '../components/ServerExpertCase'
import { ServerAdmin } from '../components/ServerAdmin'
import { serverRoles } from '../data/server-labels'
import '../components/forms.css'

export function ServerStaffPage(){
  // Состояние авторизованного сотрудника.
  const [employee,setEmployee]=useState<StaffEmployee|null>(null)
  const [loading,setLoading]=useState(true)
  const [error,setError]=useState('')
  const [selected,setSelected]=useState<StaffAppeal|null>(null)
  useEffect(()=>{
    const controller=new AbortController()
    // Проверяем существующую серверную сессию при открытии страницы.
    staffRequest<StaffEmployee>('/me','GET',undefined,controller.signal).then(setEmployee).catch(()=>{}).finally(()=>{if(!controller.signal.aborted)setLoading(false)})
    return()=>controller.abort()
  },[])
  useEffect(()=>{const expired=()=>{setEmployee(null);setSelected(null);setError('Сессия истекла. Войдите снова.')};window.addEventListener('otklik:session-expired',expired);return()=>window.removeEventListener('otklik:session-expired',expired)},[])
  // Завершаем сессию на сервере и сбрасываем состояние интерфейса.
  async function logout(){
    try{await staffRequest('/logout','POST');setEmployee(null);setSelected(null);setError('')}
    catch{setError('Не удалось завершить сессию. Повторите выход.')}
  }
  return <section className="wrap page stack">
    <PageHeading title="Серверный кабинет сотрудников">Доступ к данным определяется учётной записью.</PageHeading>
    {error&&<p className="error" role="alert">{error}</p>}
    {loading?<p role="status">Проверяем сессию…</p>:employee?<>
      <p>{employee.name} · {serverRoles[employee.role]}</p>
      <button className="button secondary self-start" type="button" onClick={()=>{void logout()}}>Выйти</button>
      {['operator','psychologist','lawyer','conflictologist'].includes(employee.role) && (selected?<ServerExpertCase key={selected.id} appeal={selected} canManage={selected.expertId===employee.id} onClose={()=>setSelected(null)}/>:<ServerQueue employee={employee} onSelect={setSelected}/>)}
      {['admin','analyst'].includes(employee.role)&&<ServerAdmin key={employee.id} employee={employee}/>}
    </>:<ServerStaffLogin onLogin={person=>{setSelected(null);setError('');setEmployee(person)}}/>}
    <Link className="text-link" to="/staff/login">Учебные кабинеты</Link>
  </section>
}
