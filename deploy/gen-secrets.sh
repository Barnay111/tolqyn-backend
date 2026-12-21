#!/usr/bin/env bash
# Создаёт .env из .env.prod.example со случайными паролями.
# Использование (на сервере, из корня проекта):
#   bash deploy/gen-secrets.sh                              # без домена: HTTP на :80
#   bash deploy/gen-secrets.sh api.tolqyn.kz                 # с доменом и HTTPS
set -euo pipefail

domain="${1:-:80}"

if [ -e .env ]; then
  echo ".env уже существует — не перезаписываю. Удалите его вручную, если нужно создать заново." >&2
  exit 1
fi

hex() { openssl rand -hex "$1"; }

admin_password="$(hex 12)"
umask 077
cat > .env <<EOF
DOMAIN=${domain}
POSTGRES_PASSWORD=$(hex 24)
REDIS_PASSWORD=$(hex 24)
JWT_SECRET=$(openssl rand -base64 48 | tr -d '\n')
ADMIN_PASSWORD=${admin_password}
EOF

echo ".env создан (права 600)."
echo "Вход в веб-кабинет: admin@eventhub.kz / ${admin_password}"
echo "Сохраните пароль в менеджере паролей — он есть только в .env на сервере."
