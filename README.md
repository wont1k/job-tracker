# Трекер откликов

REST API, в котором разработчик ведёт поиск работы: на какие вакансии откликнулся, какая там зарплатная вилка и на каком этапе каждый отклик. У каждого пользователя свои отклики, чужие ему недоступны.

## Технологии

- Go 1.26, стандартный `net/http`
- PostgreSQL 15 в Docker Compose
- `sqlx` для запросов, `goose` для миграций
- `bcrypt` для паролей, JWT для входа
- `log/slog` для логов

## Как запустить

Нужны Go 1.26 или новее, Docker и goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Все команды выполняются из корня проекта.

**1. Создать файл с настройками.** Значения из примера подходят для локального запуска. Для настоящего сервера замени пароли и `JWT_SECRET` на длинные случайные строки.

```bash
cp .env.example .env
```

**2. Запустить базу.**

```bash
docker compose up -d --wait
```

**3. Применить миграции.**

```bash
goose up
```

**4. Запустить сервер.**

```bash
go run ./cmd/api
```

Сервер доступен на `http://localhost:8080`. Остановка — Ctrl+C: сервер дождётся начатых запросов и закроет соединение с базой.

## Настройки

| Переменная | Для чего |
|---|---|
| `DATABASE_URL` | Адрес базы, обязательная |
| `JWT_SECRET` | Ключ для подписи токенов, обязательная |
| `SERVER_PORT` | Порт сервера, по умолчанию `8080` |
| `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | База, пользователь и пароль для контейнера Postgres |
| `GOOSE_DRIVER`, `GOOSE_DBSTRING`, `GOOSE_MIGRATION_DIR` | Настройки goose |

## Авторизация

Чтобы работать с откликами, нужно зарегистрироваться и войти. При входе сервер выдаёт токен, его передают в каждом запросе к `/applications`:

```
Authorization: Bearer <токен>
```

Токен действует 24 часа. Пароли хранятся в базе только в виде bcrypt-хеша.

## API

| Метод | Путь | Что делает | Нужен токен |
|---|---|---|---|
| `POST` | `/auth/register` | Зарегистрироваться | нет |
| `POST` | `/auth/login` | Войти и получить токен | нет |
| `GET` | `/applications` | Список своих откликов | да |
| `POST` | `/applications` | Создать отклик | да |
| `GET` | `/applications/{id}` | Получить отклик | да |
| `PUT` | `/applications/{id}` | Изменить отклик | да |
| `DELETE` | `/applications/{id}` | Удалить отклик | да |
| `POST` | `/applications/{id}/stages` | Добавить этап и продвинуть статус отклика | да |

### Поля пользователя

| Поле | Описание | Требования |
|---|---|---|
| `name` | Имя | обязательно, до 25 символов |
| `email` | Email | корректный адрес, до 255 символов, не должен быть занят |
| `password` | Пароль | от 8 до 72 байт |

### Поля отклика

| Поле | Описание | При создании | Можно изменить |
|---|---|---|---|
| `company` | Компания | обязательно | нет |
| `position` | Позиция | обязательно | да |
| `vacancy` | Название вакансии | обязательно | нет |
| `vacancy_url` | Ссылка на вакансию | по желанию | нет |
| `salary_min`, `salary_max` | Зарплатная вилка | по желанию | да |
| `status` | Статус отклика | всегда `applied` | да |

Статусы: `applied`, `screening`, `technical`, `final`, `offer`, `rejected`.

`company`, `position` и `vacancy` — до 255 символов. Зарплата — целое число от 0 до 2147483647; нижняя граница не должна превышать верхнюю.

Список можно фильтровать по статусу: `GET /applications?status=technical`. Без фильтра возвращаются все свои отклики.

Статус можно менять только вперёд, с пропуском промежуточных этапов.
В `rejected` можно перейти из любого статуса, кроме `offer`; из `rejected` переходов нет.
Обычное обновление отклика с тем же статусом допустимо.

### Добавление этапа собеседования

```bash
curl -X POST http://localhost:8080/applications/1/stages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"type":"technical","date":"2026-12-15T15:00:00+03:00","notes":"Техническое интервью"}'
```

`type` — `screening`, `technical` или `final`; `date` — дата и время в формате RFC3339;
`notes` — необязательные заметки. Результат нового этапа — `pending`.
Ответ — `201 Created` с созданным этапом. Одновременно статус отклика меняется на тип этапа.
Создание этапа и изменение статуса выполняются в одной транзакции: при ошибке отменяются оба изменения.
Повторный этап того же типа и возврат к предыдущему этапу возвращают `422`.
Для чужого или отсутствующего отклика возвращается `404`.
Статусы `offer` и `rejected` устанавливаются через `PUT /applications/{id}`.

### Примеры запросов

Примеры для bash, на Windows подойдёт Git Bash. В GoLand те же запросы можно выполнить из `requests.http`: токен там сохраняется сам.

Зарегистрироваться:

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name": "Gleb", "email": "gleb@example.com", "password": "password123"}'
```

Ответ `201 Created`:

```json
{
  "id": 1,
  "name": "Gleb",
  "email": "gleb@example.com",
  "created_at": "2026-12-11T17:30:36.561917Z",
  "updated_at": "2026-12-11T17:30:36.561917Z"
}
```

Войти:

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "gleb@example.com", "password": "password123"}'
```

Ответ `200 OK`:

```json
{"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}
```

Сохрани токен в переменную, остальные примеры её используют:

```bash
TOKEN="вставь_сюда_токен"
```

Создать отклик:

```bash
curl -X POST http://localhost:8080/applications \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "company": "Ozon",
    "position": "Middle",
    "vacancy": "Go-разработчик в команду логистики",
    "vacancy_url": "https://hh.ru/vacancy/1234",
    "salary_min": 400000,
    "salary_max": 450000
  }'
```

Ответ `201 Created`:

```json
{
  "id": 1,
  "company": "Ozon",
  "position": "Middle",
  "vacancy": "Go-разработчик в команду логистики",
  "vacancy_url": "https://hh.ru/vacancy/1234",
  "salary_min": 400000,
  "salary_max": 450000,
  "status": "applied",
  "user_id": 1,
  "created_at": "2026-12-11T17:30:36.685845Z",
  "updated_at": "2026-12-11T17:30:36.685845Z"
}
```

Получить список:

```bash
curl http://localhost:8080/applications \
  -H "Authorization: Bearer $TOKEN"
```

Получить один отклик:

```bash
curl http://localhost:8080/applications/1 \
  -H "Authorization: Bearer $TOKEN"
```

Изменить отклик. Достаточно передать только те поля, которые меняются:

```bash
curl -X PUT http://localhost:8080/applications/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"status": "technical"}'
```

Удалить отклик:

```bash
curl -X DELETE http://localhost:8080/applications/1 \
  -H "Authorization: Bearer $TOKEN"
```

### Ошибки

```json
{"error": "validation error: application status is invalid"}
```

| Код | Когда |
|---|---|
| `400` | Некорректный JSON (в том числе лишние данные после него) или id |
| `401` | Нет токена, токен недействителен или истёк, неверный email или пароль при входе |
| `404` | Отклик не найден или принадлежит другому пользователю |
| `405` | Метод не поддерживается для указанного маршрута |
| `409` | Email уже занят |
| `422` | Данные не прошли проверку |
| `500` | Внутренняя ошибка, подробности в логах сервера |

## Структура проекта

```
cmd/api/               точка входа: запуск и остановка сервера
internal/config/       настройки из переменных окружения
internal/database/     подключение к PostgreSQL
internal/handlers/     HTTP: разбор запросов и коды ответов
internal/service/      бизнес-правила, валидация, пароли и токены
internal/repository/   SQL-запросы
internal/middleware/   логи запросов, recover и проверка токена
internal/models/       модели данных и ошибки
migrations/            миграции базы
```

Запрос проходит слои `handler → service → repository`. Слои связаны через интерфейсы, зависимости собираются в `cmd/api/main.go`.
