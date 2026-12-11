# Запуск в Docker

Создайте в корне локальный файл `.env`, который исключён из Git:

```dotenv
POSTGRES_PASSWORD=YOUR_RANDOM_HEXADECIMAL_PASSWORD
OTK_ESCALATION_KEY=YOUR_64_CHARACTER_HEXADECIMAL_KEY
OTK_WEB_PORT=8088
```

Для пароля и ключа используйте разные случайные значения.
Пример генерации одного значения в PowerShell:

```powershell
$bytes = [byte[]]::new(32)
[Security.Cryptography.RandomNumberGenerator]::Fill($bytes)
[Convert]::ToHexString($bytes).ToLowerInvariant()
```

Сохраните ключ шифрования отдельно в надёжном месте: его потеря делает зашифрованные контакты недоступными.
Не публикуйте `.env` и не используйте примеры из тестов как рабочие пароли.

Из корня запустите:

```powershell
docker compose up --build -d
```

Frontend доступен на `http://127.0.0.1:8088`, если порт не изменён.
База данных и API не публикуются на портах хоста.
Миграции выполняются отдельным контейнером перед запуском API.

Для создания первого сотрудника задайте переменные окружения в терминале:

```powershell
$env:OTK_EMPLOYEE_USERNAME = 'your-admin-login'
$env:OTK_EMPLOYEE_NAME = 'Имя администратора'
$env:OTK_EMPLOYEE_ROLE = 'admin'
$env:OTK_EMPLOYEE_PASSWORD = 'YOUR_UNIQUE_PASSWORD_OF_AT_LEAST_12_BYTES'
docker compose run --rm --no-deps --entrypoint /app/employee -e OTK_EMPLOYEE_USERNAME -e OTK_EMPLOYEE_NAME -e OTK_EMPLOYEE_ROLE -e OTK_EMPLOYEE_PASSWORD api
Remove-Item Env:OTK_EMPLOYEE_PASSWORD
```

Дальнейшие учётные записи создаются в `/staff/server` администратором.
Для локального запуска без Docker тот же инструмент доступен из `backend` как `go run ./cmd/employee`.
Сотрудники по умолчанию не создаются, общего пароля для входа нет.

Остановка: `docker compose down` без удаления тома базы.
Для публичного размещения нужен сервер с Docker, домен и HTTPS перед Nginx.
Не публикуйте порт разработки Vite, PostgreSQL или API напрямую.
Конфигурация Nginx отключает журналы запросов и не передаёт IP пользователя в API.
Проект остаётся учебным: классификатор использует синтетические примеры и не заменяет оценку специалиста.
