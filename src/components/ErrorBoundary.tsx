// Перехват ошибок отрисовки React, чтобы вместо пустой страницы показать сообщение.
import { Component, type ReactNode } from 'react'

export class ErrorBoundary extends Component<{children:ReactNode},{failed:boolean}> {
  state={failed:false}
  static getDerivedStateFromError(){return {failed:true}}
  render(){
    if(this.state.failed)return <main className="wrap page narrow stack" role="alert">
      <h1>Не удалось показать страницу</h1>
      <p>Сохраните номер обращения, если он у вас есть. После обновления его потребуется ввести снова.</p>
      <button className="button" onClick={()=>window.location.reload()}>Обновить страницу</button>
      <a className="text-link" href="/">На главную</a>
    </main>
    return this.props.children
  }
}
