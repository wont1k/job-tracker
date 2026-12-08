# Трекер откликов

REST API, в котором разработчик ведёт поиск работы: на какие вакансии откликнулся, какая там зарплатная вилка и на каком этапе каждый отклик.

## Технологии

- Go 1.26, стандартный `net/http`
- PostgreSQL 15 в Docker Compose
- `sqlx` для запросов, `goose` для миграций
- `log/slog` для логов

## Как запустить

Нужны Go 1.26 или новее, Docker и goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Все команды выполняются из корня проекта.

**1. Создать файл с настройками.** Значения из примера подходят для локального запуска.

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
| `SERVER_PORT` | Порт сервера, по умолчанию `8080` |
| `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | База, пользователь и пароль для контейнера Postgres |
| `GOOSE_DRIVER`, `GOOSE_DBSTRING`, `GOOSE_MIGRATION_DIR` | Настройки goose |

## API

| Метод | Путь | Что делает |
|---|---|---|
| `GET` | `/applications` | Список откликов |
| `POST` | `/applications/create` | Создать отклик |
| `GET` | `/applications/{id}` | Получить отклик |
| `PUT` | `/applications/{id}` | Изменить отклик |
| `DELETE` | `/applications/{id}` | Удалить отклик |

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

### Примеры запросов

Примеры для bash, на Windows подойдёт Git Bash.

Создать отклик:

```bash
curl -X POST http://localhost:8080/applications/create \
  -H "Content-Type: application/json" \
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
  "created_at": "2026-12-08T15:03:23.328521Z",
  "updated_at": "2026-12-08T15:03:23.328521Z"
}
```

Получить список:

```bash
curl http://localhost:8080/applications
```

Получить один отклик:

```bash
curl http://localhost:8080/applications/1
```

Изменить отклик. Достаточно передать только те поля, которые меняются:

```bash
curl -X PUT http://localhost:8080/applications/1 \
  -H "Content-Type: application/json" \
  -d '{"status": "technical"}'
```

Удалить отклик:

```bash
curl -X DELETE http://localhost:8080/applications/1
```

### Ошибки

```json
{"error": "validation error: application status is invalid"}
```

| Код | Когда |
|---|---|
| `400` | Некорректный JSON или id |
| `404` | Отклик не найден |
| `422` | Данные не прошли проверку |
| `500` | Внутренняя ошибка, подробности в логах сервера |

## Структура проекта

```
cmd/api/               точка входа: запуск и остановка сервера
internal/config/       настройки из переменных окружения
internal/database/     подключение к PostgreSQL
internal/handlers/     HTTP: разбор запросов и коды ответов
internal/service/      бизнес-правила и валидация
internal/repository/   SQL-запросы
internal/middleware/   логи запросов и recover
internal/models/       модели данных и ошибки
migrations/            миграции базы
```

Запрос проходит слои `handler → service → repository`. Слои связаны через интерфейсы, зависимости собираются в `cmd/api/main.go`.
