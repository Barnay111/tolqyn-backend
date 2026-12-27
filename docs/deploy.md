# Деплой на VPS (PS Cloud, Ubuntu 22.04)

Схема без домена: HTTPS даёт Vercel, где живёт сайт-кабинет (репозиторий `tolqyn-web`).

```
браузер / приложение ──https──▶ tolqyn-nine.vercel.app
                                   ├─ /          сайт-кабинет (статика на Vercel)
                                   ├─ /api/*   ──http──▶ VPS:80 caddy ──▶ backend (Go) ──▶ postgres, redis
                                   └─ /legal/* ──http──▶ VPS:80 caddy ──▶ backend
```

Наружу открыт только Caddy. Postgres, Redis и backend доступны только внутри docker-сети.
Файлы: `docker-compose.prod.yml`, `deploy/Caddyfile`, `deploy/gen-secrets.sh`, `.env.prod.example`.

Когда появится домен (например `api.tolqyn.kz`): A-запись на IP сервера, `DOMAIN=api.tolqyn.kz` в `.env`,
`docker compose -f docker-compose.prod.yml up -d caddy` — Caddy сам получит сертификат. Затем в `vercel.json` репозитория tolqyn-web
поменяйте `http://<IP>` на `https://api.tolqyn.kz`, чтобы трафик Vercel → сервер тоже шёл по HTTPS.

Ниже `203.0.113.10` — пример; подставьте IP сервера.

## 1. Подготовка сервера

```bash
ssh root@203.0.113.10

apt update && apt upgrade -y

# swap 2 ГБ: сборка Go на маленьком тарифе иначе может упасть по памяти
fallocate -l 2G /swapfile && chmod 600 /swapfile && mkswap /swapfile && swapon /swapfile
echo '/swapfile none swap sw 0 0' >> /etc/fstab

# файрвол: SSH, HTTP, HTTPS (443/udp — HTTP/3)
ufw allow OpenSSH && ufw allow 80/tcp && ufw allow 443/tcp && ufw allow 443/udp
ufw --force enable

# Docker + compose plugin
curl -fsSL https://get.docker.com | sh
docker compose version
```

Рекомендуется: вход по SSH-ключу вместо пароля (`ssh-copy-id root@203.0.113.10` с Mac, затем в `/etc/ssh/sshd_config` — `PasswordAuthentication no` и `systemctl restart ssh`). Сначала убедитесь, что вход по ключу работает.

## 2. Код на сервер

```bash
sudo mkdir -p /opt/tolqyn && sudo chown $USER /opt/tolqyn
git clone https://github.com/Barnay111/tolqyn-backend.git /opt/tolqyn
```

## 3. Секреты

На сервере:

```bash
cd /opt/tolqyn
bash deploy/gen-secrets.sh          # без домена; с доменом: bash deploy/gen-secrets.sh api.tolqyn.kz
```

Скрипт создаёт `.env` со случайными паролями и печатает пароль админа (`admin@eventhub.kz`) — **сохраните его** в менеджер паролей.
При старте backend заменяет им демо-пароль `Admin123!` из миграции, так что демо-пароль на сервере не работает.
Сменить пароль админа: поправьте `ADMIN_PASSWORD` в `.env` и выполните `docker compose -f docker-compose.prod.yml up -d backend`.

`.env` не теряйте: без `POSTGRES_PASSWORD` не подключиться к уже созданной базе.

## 4. Запуск

```bash
cd /opt/tolqyn
docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml ps        # все сервисы running / healthy
docker compose -f docker-compose.prod.yml logs -f caddy backend   # Ctrl+C для выхода
```

Проверка с Mac:

```bash
curl -s http://203.0.113.10/api/v1/cities | head -c 300          # напрямую
curl -s https://tolqyn-nine.vercel.app/api/v1/cities | head -c 300 # через Vercel
curl -sI https://tolqyn-nine.vercel.app/legal/privacy.html | head -1 # 200
```

И откройте `https://tolqyn-nine.vercel.app` — должен открыться веб-кабинет и работать вход.

## 5. Наполнить ленту — до отправки на ревью

В боевой базе **нет демо-ивентов**. Если ревьюер откроет приложение и увидит пустую ленту, это почти гарантированный отказ (Apple 2.1 / 4.2).

1. Войдите в `https://tolqyn-nine.vercel.app` как `admin@eventhub.kz`.
2. Создайте (или используйте готовые проверенные) организации и опубликуйте несколько реальных ивентов в городе по умолчанию — Кызылорде — и желательно ещё в паре городов.
3. Проверьте в собранном приложении, что лента показывает именно их.

## 6. Сборка приложения

```bash
cd mobile
flutter build ipa       --dart-define=SERVER_URL=https://tolqyn-nine.vercel.app
flutter build appbundle --dart-define=SERVER_URL=https://tolqyn-nine.vercel.app
```

Ссылки для App Store Connect и Play Console: `https://tolqyn-nine.vercel.app/legal/privacy.html`, `https://tolqyn-nine.vercel.app/legal/terms.html` (подробнее — `docs/store-publishing.md`).

## 7. Обновление

```bash
cd /opt/tolqyn && git pull && docker compose -f docker-compose.prod.yml up -d --build
docker image prune -f
```

Миграции базы применяются автоматически при старте backend.

## 8. Резервные копии

Сервис `backup` раз в сутки делает дамп базы (`tolqyn-ДАТА.dump`) и архив постеров (`uploads-ДАТА.tar.gz`, том `uploads`)
в `/opt/tolqyn/backups/` и хранит 14 дней.
Дампы лежат на том же сервере — периодически забирайте их к себе (или включите платное резервное копирование в PS Cloud):

```bash
rsync -az root@203.0.113.10:/opt/tolqyn/backups/ ~/tolqyn-backups/
```

Восстановление из дампа:

```bash
cd /opt/tolqyn
docker compose -f docker-compose.prod.yml stop backend
docker compose -f docker-compose.prod.yml exec -T postgres \
  pg_restore -U tolqyn -d tolqyn --clean --if-exists < backups/tolqyn-2026-12-12.dump
docker compose -f docker-compose.prod.yml start backend
```

Восстановление постеров:

```bash
docker run --rm -v tolqyn_uploads:/u -v /opt/tolqyn/backups:/b alpine \
  sh -c 'tar -xzf /b/uploads-2026-12-12.tar.gz -C /u && chown -R 65532:65532 /u'
```

## Частые проблемы

| Симптом | Причина |
|---|---|
| Caddy в логах: `challenge failed` / нет сертификата | Домен ещё не указывает на IP сервера или закрыты порты 80/443 |
| На Vercel `/api` отвечает 502 | Бэкенд не запущен или закрыт порт 80 (`ufw status`) |
| Сборка падает с `killed` / `signal: killed` | Мало памяти — проверьте, что swap включён (`free -h`) |
| backend перезапускается, в логах `ADMIN_PASSWORD` | Пароль короче 12 символов |
| backend: `password authentication failed` | Поменяли `POSTGRES_PASSWORD` после первого запуска — у созданной базы остался старый пароль |
