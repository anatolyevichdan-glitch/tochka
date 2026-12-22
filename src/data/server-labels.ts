// Русские названия серверных ролей, статусов и других кодов интерфейса.
export const serverRoles:Record<string,string>={
  operator:'Оператор',
  psychologist:'Психолог',
  conflictologist:'Конфликтолог',
  lawyer:'Юрист',
  admin:'Администратор',
  analyst:'Аналитик',
}
export const serverStatuses:Record<string,string>={
  new:'Новое',
  waiting:'Ожидает специалиста',
  active:'В работе',
  closed:'Завершено',
}
export const serverPriorities:Record<string,string>={
  urgent:'Срочно',
  normal:'Обычное',
  low:'Не срочно',
}
