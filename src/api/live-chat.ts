// Подключение WebSocket для получения сообщений без перезагрузки.
import type { MessagePage } from './messages'

export function subscribeChat(path:string,number:string,onPage:(page:MessagePage)=>void):()=>void{
  let stopped=false
  let socket:WebSocket|null=null
  let timer:ReturnType<typeof setTimeout>|undefined
  function connect(){
    if(stopped)return
    // Выбираем защищённый WSS для HTTPS и WS для локального HTTP.
    const protocol=window.location.protocol==='https:'?'wss:':'ws:'
    try{socket=new WebSocket(protocol+'//'+window.location.host+path)}
    catch{timer=setTimeout(connect,5000);return}
    // После соединения передаём номер обращения и начальный курсор.
    socket.onopen=()=>socket?.send(JSON.stringify({number,after:'0'}))
    // Разбираем полученную страницу сообщений.
    socket.onmessage=event=>{
      if(stopped)return
      try{
        const page=JSON.parse(event.data) as MessagePage
        if(Array.isArray(page.messages)&&typeof page.nextCursor==='string')onPage(page)
      }catch{/* REST refresh remains available if a frame is malformed. */}
    }
    // При разрыве пытаемся восстановить соединение через пять секунд.
    socket.onclose=()=>{if(!stopped)timer=setTimeout(connect,5000)}
    socket.onerror=()=>socket?.close()
  }
  connect()
  return()=>{stopped=true;if(timer)clearTimeout(timer);if(socket){socket.onclose=null;socket.onerror=null;socket.close()}}
}
