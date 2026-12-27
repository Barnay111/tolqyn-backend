# Tolqyn — backend

Go API платформы мероприятий Tolqyn (Кызылорда и Казахстан).

Связанные репозитории:
- [tolqyn-web](https://github.com/Barnay111/tolqyn-web) — веб-кабинет организатора (React, Vercel)
- [events_hub](https://github.com/Barnay111/events_hub) — мобильное приложение (Flutter)

## 🚀 Технологический стек бэкенда

- **Язык**: Go 1.27
- **HTTP**: `net/http` + [chi](https://github.com/go-chi/chi)
- **База данных**: PostgreSQL 16 через [pgx](https://github.com/jackc/pgx), чистый SQL
- **Миграции**: встроенные SQL-файлы (`internal/database/migrations`), применяются при старте
- **Кэширование**: Redis (необязательно — без него сервер работает без кэша)
- **Безопасность**: JWT (access + refresh), bcrypt
- **Контейнеризация**: Docker & Docker Compose

---

## 🏗 Структура

- `cmd/server` — точка входа: конфигурация, миграции, HTTP-сервер, корректное завершение.
- `internal/config` — переменные окружения (см. `.env.example`).
- `internal/database` — пул соединений и мигратор (таблица `schema_migrations`, advisory lock).
- `internal/handler` — маршруты, права доступа, CORS; интеграционные тесты API.
- `internal/service` — бизнес-логика: авторизация, профиль, организации, мероприятия, модерация, избранное.
- `internal/store` — SQL-запросы.
- `internal/model` — доменные типы и JSON-формат ответов.
- `internal/web` — формат ответов (`success` / `data` / `message`), ошибки, валидация, языки (ru/kk/en), пагинация.
- `internal/security` — JWT, bcrypt, текущий пользователь.
- `internal/cache` — кэш справочников в Redis.
- `static/legal` — политика конфиденциальности, соглашение, удаление аккаунта (`/legal/*.html`).

---

## 🛠 Быстрый запуск

### 1. Запуск через Docker Compose (Рекомендуется)

Запуск PostgreSQL 16, Redis и готового приложения backend:

```bash
docker compose up --build -d   # локально; деплой на сервер — docs/deploy.md
```

API будет доступен по адресу `http://localhost:8080`. Веб-кабинет запускается из [tolqyn-web](https://github.com/Barnay111/tolqyn-web) (`npm run dev`).

### 2. Локальный запуск (для разработки)

1. Запустите PostgreSQL и Redis (например, `docker-compose up postgres redis -d`).
2. Запустите сервер (настройки по умолчанию совпадают с docker-compose, см. `.env.example`):
   ```bash
   go run ./cmd/server
   ```
   Миграции применяются автоматически. База, созданная прежним Java-бэкендом (Liquibase), подхватывается без пересоздания.

---

## 📚 API

Все ответы: `{"success": true, "message"?: "...", "data"?: ..., "timestamp": "..."}`; ошибки:
`{"success": false, "status", "error", "message", "path", "validationErrors"?, "timestamp"}`.
Язык сообщений валидации — по заголовку `Accept-Language` (ru, kk, en). Авторизация — `Authorization: Bearer <accessToken>`.

| Метод и путь | Доступ | Назначение |
|---|---|---|
| `POST /api/v1/auth/register`, `/login`, `/refresh`, `/logout` | все | регистрация, вход, обновление и отзыв токенов |
| `GET /api/v1/cities`, `/categories`, `/tags` | все | справочники |
| `GET /api/v1/events` | все | лента: `cityId`, `categoryId`, `organizationId`, `format`, `audience`, `free`, `hasCertificate`, `hasPrizes`, `keyword`, `startDateFrom/To`, `activeFrom/To`, `openRegistrationOnly`, `page`, `size` (≤100), `sort=startAt,asc` |
| `GET /api/v1/events/{id}` | все; черновики — автор, участники организации, модераторы | карточка мероприятия |
| `GET /api/v1/organizations/{id}` | все | публичный профиль подтверждённой организации |
| `POST /api/v1/organizations`, `GET /api/v1/organizations/me` | вход | заявка на организацию, мои организации |
| `GET/PATCH/DELETE /api/v1/users/me` | вход | профиль, изменение, удаление аккаунта |
| `GET /api/v1/users/me/favorites`, `POST/DELETE /api/v1/users/me/favorites/{eventId}` | вход | избранное |
| `GET/POST /api/v1/organizer/events`, `PATCH /api/v1/organizer/events/{id}`, `POST .../{id}/submit` | организатор, админ | кабинет: список (`organizationId`), создание, правка, отправка на модерацию |
| `POST /api/v1/organizer/uploads` | организатор, админ | загрузка постера: multipart-поле `file`, JPEG/PNG/WebP до 5 МБ, ответ `{"url": "https://…/uploads/<uuid>.jpg"}`; ссылку передают в `imageUrl` события (`""` убирает постер) |
| `GET /uploads/{name}` | все | загруженные постеры (том `uploads`, кэш навсегда — имена случайные) |
| `GET /api/v1/admin/events/pending`, `POST /api/v1/admin/events/{id}/approve`, `POST .../{id}/reject` | модератор, админ | модерация мероприятий |
| `GET /api/v1/admin/events?status=&q=&page=&size=`, `POST .../{id}/publish`, `POST .../{id}/unpublish`, `DELETE /api/v1/admin/events/{id}` | админ | админ-панель: все мероприятия, публикация сразу без модерации, снятие (статус `ARCHIVED`), удаление |
| `GET /api/v1/admin/organizations/pending`, `PATCH /api/v1/admin/organizations/{id}/verify?approve=true` | модератор, админ | проверка организаций |
| `GET /actuator/health`, `GET /legal/*.html` | все | проверка работы, юридические страницы |

---

## 🧪 Тестирование

Модульные тесты и интеграционные тесты API на настоящем PostgreSQL.
Интеграционные тесты **очищают** указанную базу — используйте отдельную:

```bash
createdb tolqyn_test
TEST_DATABASE_URL="postgres://$(whoami)@localhost:5432/tolqyn_test?sslmode=disable" go test ./...
```

Без `TEST_DATABASE_URL` интеграционные тесты пропускаются.

---

## 👥 Роли и тестовая учётная запись

В стартовой миграции предустановлена учётная запись администратора. Пароль ниже — только для локальной разработки: на сервере его заменяет переменная `ADMIN_PASSWORD` (см. [docs/deploy.md](docs/deploy.md)).
- **Email**: `admin@eventhub.kz`
- **Пароль**: `Admin123!`
- **Роли**: `ADMIN`, `MODERATOR`, `USER`
