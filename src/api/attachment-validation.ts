// Клиентская проверка вложений перед отправкой на сервер.
export function validateAttachments(existing: number, added: readonly {size:number}[]): string | null {
  if(existing+added.length>5)return 'В обращении допускается до пяти файлов.'
  if(added.some(file=>file.size<1||file.size>10*1024*1024))return 'Размер каждого файла должен быть от 1 байта до 10 МБ.'
  return null
}
