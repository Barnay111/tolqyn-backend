# Tolqyn — backend

Go API для афиши мероприятий Tolqyn: лента событий, кабинет организатора, модерация, юридические страницы (`/legal`).

Связанные репозитории:
- [tolqyn-web](https://github.com/Barnay111/tolqyn-web) — сайт-кабинет организатора (Vercel)
- мобильное приложение (Flutter) — в [events_hub](https://github.com/Barnay111/events_hub)

## Локально

```bash
docker compose up -d --build     # postgres, redis и API на http://localhost:8080
```

Без Docker: `cp .env.example .env`, поднимите Postgres и Redis, затем `go run ./cmd/server`.

## Сервер

Инструкция: [docs/deploy.md](docs/deploy.md). Коротко:

```bash
git clone https://github.com/Barnay111/tolqyn-backend.git /opt/tolqyn && cd /opt/tolqyn
bash deploy/gen-secrets.sh
docker compose -f docker-compose.prod.yml up -d --build
```
