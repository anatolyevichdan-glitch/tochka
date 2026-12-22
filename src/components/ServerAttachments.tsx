// Загрузка, отображение и получение вложений серверного обращения.
import { useEffect, useState } from 'react'
import { validateAttachments } from '../api/attachment-validation'
import { RecordAudio } from './RecordAudio'

type Attachment={id:string;name:string;type:string;size:number}
export function ServerAttachments({number,appealId}:{number?:string;appealId?:string}){
  const [files,setFiles]=useState<Attachment[]>([])
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const [recording,setRecording]=useState(false)
  const [listing,setListing]=useState(true)
  const endpoint=appealId?`/api/staff/appeals/${appealId}/attachments`:'/api/appeals/attachments'
  const headers:HeadersInit=number?{Authorization:'Bearer '+number}:{}
  async function load(signal?:AbortSignal){
    setListing(true)
    try{const r=await fetch(endpoint,{headers,signal,cache:'no-store',credentials:'same-origin',redirect:'error'});if(!r.ok)throw new Error();const data=await r.json();if(!signal?.aborted)setFiles(data)}
    catch{if(!signal?.aborted)setError('Не удалось загрузить вложения.')}
    finally{if(!signal?.aborted)setListing(false)}
  }
  useEffect(()=>{setFiles([]);const c=new AbortController();void load(c.signal);return()=>c.abort()},[number,appealId])
  async function upload(added:File[]){
    if(busy||!number)return;setBusy(true);setError('')
    try{
      const invalid=validateAttachments(files.length,added);if(invalid)throw new Error(invalid)
      for(const file of added){
        const body=new FormData();body.append('file',file)
        const r=await fetch(endpoint,{method:'POST',headers,body,cache:'no-store',credentials:'omit',redirect:'error'})
        if(!r.ok)throw new Error('Файл не принят. Разрешены изображения, PDF и аудио; завершённые обращения недоступны для загрузки.')
      }
    }catch(cause){setError(cause instanceof Error?cause.message:'Загрузка не подтверждена. Обновите список перед повтором.')}
    finally{await load();setBusy(false)}
  }
  async function download(file:Attachment){
    try{
      const r=await fetch(endpoint+'/'+file.id,{headers,cache:'no-store',credentials:'same-origin',redirect:'error'})
      if(!r.ok)throw new Error()
      const url=URL.createObjectURL(await r.blob());const anchor=document.createElement('a')
      anchor.href=url;anchor.download=file.name;anchor.click();window.setTimeout(()=>URL.revokeObjectURL(url),1000)
    }catch{setError('Файл недоступен.')}
  }
  return <section className="panel stack">
    <h2 className="text-xl">Вложения</h2>
    {error&&<p className="error" role="alert">{error}</p>}
    <button className="button secondary self-start" onClick={()=>{void load()}}>Обновить список файлов</button>
    {listing&&<p role="status">Загружаем вложения…</p>}
    {!listing&&!files.length&&!error&&<p>Вложений пока нет.</p>}
    {files.map(f=><button className="text-link self-start break-all" key={f.id} onClick={()=>{void download(f)}}>{f.name} · {Math.ceil(f.size/1024)} КБ</button>)}
    {number&&<>
      <label className="field">Добавить файл<input type="file" multiple accept="image/*,audio/*,.pdf" disabled={busy||recording||files.length>=5} onChange={e=>{const added=Array.from(e.target.files??[]);e.target.value='';void upload(added)}}/></label>
      <RecordAudio disabled={busy||files.length>=5} onAdd={added=>{void upload(added)}} onBusy={setRecording}/>
      <p className="subtle">До пяти файлов на обращение, каждый до 10 МБ. При сбое обновите список перед повтором загрузки.</p>
    </>}
  </section>
}
