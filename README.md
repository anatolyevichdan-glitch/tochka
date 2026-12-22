Отклик - курсовой проект платформы анонимной поддержки с интерфейсом для заявителей и сотрудников.

Работающий сайт: https://otklik.157.228.74.13.sslip.io/
Вход сотрудников: https://otklik.157.228.74.13.sslip.io/staff/login

Frontend написан на React и TypeScript, backend - на Go, данные хранятся в PostgreSQL 16.
Для локального запуска нужны Node.js 22 или новее и Git: выполните `git clone https://github.com/anatolyevichdan-glitch/tochka.git`, затем `cd tochka`, `npm ci` и `npm run dev`, после чего откройте адрес Vite, обычно `http://localhost:5173`.
Для работы серверных обращений нужны Go 1.26 или новее и PostgreSQL 16: настройте `OTK_DATABASE_URL` и из папки `backend` последовательно запустите `go run ./cmd/migrate` и `go run ./cmd/api` по [инструкции](docs/local-development.md).
В режиме разработки Vite перенаправляет запросы `/api` на локальный сервер с портом 8080.
Серверная часть поддерживает обращения по трек-номеру, переписку, вложения, авторизацию сотрудников, назначение специалистов и обезличенные отчёты.
Проверить frontend можно командами `npm test` и `npm run build`, а расположение встроенных тестов и команды для backend описаны в [инструкции по модульному тестированию](docs/unit-testing.md).

teacher_operator	5654072318f8b57cc8c7a44d1b20171e8523
teacher_psychologist	772a098e6b78a6e448af9148d51e1d9de818
teacher_conflictologist	58fbd2559909de9b101a72621b9595b83350
teacher_lawyer	25038987b5426222a994b813453976981634
teacher_admin	a6816357bde01497e58490e2d6b1d28caa7d
teacher_analyst	101ec5a67000069afa0d4f07050a2f936dca
