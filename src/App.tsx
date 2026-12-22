// Маршрутизация React Router: связываем URL со страницами приложения.
import type { ComponentType } from 'react'
import { Route, Routes } from 'react-router-dom'
import { Layout } from './components/Layout'

// Импортируем компоненты страниц из папки pages.
const pages = import.meta.glob<Record<string, ComponentType>>('./pages/*Page.tsx', { eager: true })
// Список адресов и соответствующих компонентов.
const routes = [
  ['/', 'HomePage'],
  ['/about', 'AboutPage'],
  ['/how-it-works', 'HowItWorksPage'],
  ['/help', 'HelpPage'],
  // Основные адреса работают с PostgreSQL.
  ['/appeal/new', 'ServerNewAppealPage'],
  ['/appeal/check', 'ServerCheckAppealPage'],
  ['/demo/appeal/new', 'NewAppealPage'],
  ['/demo/appeal/check', 'CheckAppealPage'],
  ['/appeal/chat', 'ServerChatPage'],
  ['/appeal/server/new', 'ServerNewAppealPage'],
  ['/appeal/server/check', 'ServerCheckAppealPage'],
  ['/demo/appeal/:id/chat', 'AppealChatPage'],
  ['/appeal/:id/chat', 'AppealChatPage'],
  ['/staff/login', 'ServerStaffPage'],
  ['/demo/staff/login', 'StaffLoginPage'],
  ['/staff/server', 'ServerStaffPage'],
  ['/escalation','EscalationPage'],
  ['/operator', 'ServerStaffPage'],
  ['/expert', 'ServerStaffPage'],
  ['/admin', 'ServerStaffPage'],
  // Локальные примеры отделены от серверных кабинетов.
  ['/demo/operator', 'OperatorPage'],
  ['/demo/expert', 'ExpertPage'],
  ['/demo/admin', 'AdminPage'],
  ['*', 'NotFoundPage'],
]

// Создаём маршруты внутри общего шаблона Layout.
export function App() {
  return <Routes>
    <Route element={<Layout />}>
      {routes.map(([path, name]) => {
        const Page = pages['./pages/' + name + '.tsx']?.[name]
        return Page && <Route key={path} path={path} element={<Page />} />
      })}
    </Route>
  </Routes>
}
