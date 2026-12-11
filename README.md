# Заявки на премирование

Веб-приложение для подачи заявок на премирование. Клиентская часть работает с демонстрационными данными. HTTP API поддерживает регистрацию, проверку доступности логина, вход по логину и паролю, профиль пользователя и загрузку аватара, подачу и редактирование заявки, изменение статуса заявки администратором, список заявок с фильтром и загрузку подтверждающих документов при подаче.

## Запуск API

При запущенном Docker выполните команды из корня проекта. Утилита `htpasswd` запросит пароль для локальной учётной записи `local-demo`.

```sh
export APP_DEMO_PASSWORD_HASH="$(htpasswd -nBC 12 local-demo | cut -d: -f2-)"
docker-compose up --build --wait
```

Если Docker распознаёт Compose как плагин, можно использовать `docker compose up --build --wait`.

Чтобы войти, отправьте в `POST /api/v1/auth/login` JSON с полями `login` и `password`. Для запроса профиля подставьте `userId` и `token` из ответа. Токен действует семь суток.

```sh
curl -H "Authorization: Bearer ${SPBU_SESSION_TOKEN}" \
  'http://127.0.0.1:8080/api/v1/personal-data?userId=local-demo'
```

Чтобы установить или заменить аватар, передайте PNG или JPEG размером до 40 МБ (40 000 000 байт включительно). При успешной загрузке сервер возвращает `204`.

```sh
curl -X PUT -H "Authorization: Bearer ${SPBU_SESSION_TOKEN}" \
  -F 'avatar=@photo.jpg' \
  'http://127.0.0.1:8080/api/v1/personal-data/avatar?userId=local-demo'
```

Команды сборки и запуска описаны в [Memory Bank](memory-bank/playbook.md). Устройство клиентской части описано в [архитектуре](memory-bank/architecture.md).
