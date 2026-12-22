// Кабинет администратора и аналитика. Получение статистики, управление сотрудниками и экспорт Excel.
import { useEffect, useState } from 'react'
import { staffRequest, type StaffEmployee, type ManagedEmployee } from '../api/staff'
import { serverCategories, type ServerCategory } from '../api/appeals'
import { ServerEmployeeEditor } from './ServerEmployeeEditor'
import { serverRoles,serverStatuses } from '../data/server-labels'

type Total={category:ServerCategory;status:string;count:number}
export function ServerAdmin({employee}:{employee:StaffEmployee}){
  const [totals,setTotals]=useState<Total[]>([])
  const [daily,setDaily]=useState<{day:string;count:number}[]>([])
  const [people,setPeople]=useState<ManagedEmployee[]>([])
  const [error,setError]=useState('')
  const [employeeQuery,setEmployeeQuery]=useState('')
  const [activeOnly,setActiveOnly]=useState(false)
  const [editing,setEditing]=useState<ManagedEmployee|null|undefined>()
  // Получаем агрегированные данные через API; список сотрудников доступен администратору.
  async function load(){
    try{setTotals(await staffRequest<Total[]>('/statistics'));setDaily(await staffRequest<{day:string;count:number}[]>('/statistics/daily'));if(employee.role==='admin')setPeople(await staffRequest<ManagedEmployee[]>('/employees'));setError('')}
    catch{setError('Данные недоступны. Проверьте сессию.')}
  }
  useEffect(()=>{void load()},[employee.id])
  // Формируем Excel-отчёт из полученной статистики.
  async function report(){
    try{
      // Загружаем библиотеку экспорта только при необходимости.
      const {default:writeXlsxFile}=await import('write-excel-file')
      await writeXlsxFile([[
        [{value:'Категория'},{value:'Статус'},{value:'Количество'}],
        ...totals.map(t=>[{value:serverCategories[t.category]},{value:serverStatuses[t.status]},{value:t.count,type:Number}]),
      ],[[{value:'Дата UTC'},{value:'Количество'}],...daily.map(d=>[{value:d.day},{value:d.count,type:Number}])]],{sheets:['Категории и статусы','Динамика за 30 дней'],fileName:'otklik-statistics.xlsx'})
    }catch{setError('Не удалось сохранить отчёт.')}
  }
  return <div className="stack">
    {error&&<p className="error" role="alert">{error}</p>}
    <div className="actions"><button className="button secondary" onClick={()=>{void load()}}>Обновить данные</button><button className="button" onClick={()=>{void report()}}>Экспорт XLSX</button></div>
    <h2 className="text-2xl">Обезличенная статистика</h2>
    {!totals.length&&<p>Обращений пока нет.</p>}
    {totals.map(t=><p key={t.category+t.status}>{serverCategories[t.category]} · {serverStatuses[t.status]}: {t.count}</p>)}
    <h2 className="text-2xl">Динамика за 30 дней</h2>
    <ol aria-label="Количество обращений по дате UTC">{daily.map(d=><li key={d.day}>{d.day}: {d.count}</li>)}</ol>
    {employee.role==='admin'&&<>
      <h2 className="text-2xl">Сотрудники</h2><button className="button self-start" onClick={()=>setEditing(null)}>Добавить сотрудника</button>
      {editing!==undefined&&<ServerEmployeeEditor currentAdminId={employee.id} key={editing?.id??'new'} employee={editing} onCancel={()=>setEditing(undefined)} onSaved={()=>{setEditing(undefined);void load()}}/>}
      <label className="field">Поиск сотрудника<input className="input" value={employeeQuery} onChange={e=>setEmployeeQuery(e.target.value)}/></label>
      <label className="checkbox"><input type="checkbox" checked={activeOnly} onChange={e=>setActiveOnly(e.target.checked)}/>Только активные</label>
      {people.filter(p=>(!activeOnly||p.active)&&(p.name+' '+p.username+' '+serverRoles[p.role]).toLowerCase().includes(employeeQuery.trim().toLowerCase())).map(p=><article className="panel actions" key={p.id}><strong>{p.name}</strong><span>{serverRoles[p.role]} · {p.active?'Активен':'Отключён'}</span><button className="button secondary" onClick={()=>setEditing(p)}>Изменить</button></article>)}
    </>}
  </div>
}
