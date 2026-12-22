# Пояснения к SQL-миграциям

Старые SQL-файлы не изменяются: migrate.go проверяет SHA-256 применённых миграций. Даже комментарий изменяет контрольную сумму.

| Миграция | Назначение |
|---|---|
| 001_initial.sql | Создаёт employees, appeals, appeal_colleagues, messages, attachments и индексы. |
| 002_message_sequence.sql | Добавляет sequence сообщения и last_message_sequence обращения. |
| 003_staff_sessions.sql | Хеш токена сотрудника, срок действия 8 часов. |
| 004_staff_requests.sql | Запросы на передачу обращения или подключение коллеги. |
| 005_attachment_content.sql | Содержимое вложения в BYTEA. |
| 006_escalations.sql | Зашифрованный контакт и одноразовый токен. |
| 007_classification.sql | Предложенная категория и кризисный признак. |

## Связи таблиц

- appeals.expert_id и preferred_expert_id ссылаются на employees.id.
- messages.appeal_id и attachments.appeal_id ссылаются на appeals.id.
- appeal_colleagues связывает обращения и дополнительных сотрудников составным ключом.
- attachment_content.attachment_id ссылается на attachments.id и является первичным ключом.
- staff_sessions.employee_id ссылается на employees.id.
- staff_requests хранит обращение, запрашивающего и целевого сотрудника.
- escalations.appeal_id является первичным и внешним ключом.
- schema_migrations создаётся программно и хранит имя, контрольную сумму и время применения.

PRIMARY KEY идентифицирует запись. FOREIGN KEY связывает таблицы. UNIQUE запрещает дубликаты. CHECK проверяет допустимые значения. NOT NULL запрещает отсутствие обязательного значения. Индексы ускоряют поиск и сортировку.
