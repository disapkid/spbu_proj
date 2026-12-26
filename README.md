# Заявки на премирование

[![CI](https://img.shields.io/github/actions/workflow/status/disapkid/spbu_proj/ci.yml?branch=main&event=push&label=CI&logo=githubactions&logoColor=white)](https://github.com/disapkid/spbu_proj/actions/workflows/ci.yml?query=branch%3Amain)
[![Покрытие Go](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fdisapkid%2Fspbu_proj%2Fbadges%2Fcoverage.json)](memory-bank/playbook.md#покрытие-go)
[![Go](https://img.shields.io/github/go-mod/go-version/disapkid/spbu_proj?filename=backend%2Fgo.mod&label=Go&logo=go&logoColor=white&color=00ADD8)](backend/go.mod)
[![TypeScript](https://img.shields.io/github/package-json/dependency-version/disapkid/spbu_proj/dev/typescript?filename=frontend%2Fpackage.json&label=TypeScript&logo=typescript&logoColor=white&color=3178C6)](frontend/package.json)
[![Docker](https://img.shields.io/github/check-runs/disapkid/spbu_proj/main?nameFilter=%D0%A1%D0%B1%D0%BE%D1%80%D0%BA%D0%B0%20Docker%20%D0%B8%20%D0%BF%D1%80%D0%BE%D0%B2%D0%B5%D1%80%D0%BA%D0%B0%20%D0%BF%D1%80%D0%B8%D0%BB%D0%BE%D0%B6%D0%B5%D0%BD%D0%B8%D1%8F&label=Docker&logo=docker&logoColor=white)](https://github.com/disapkid/spbu_proj/actions/workflows/ci.yml?query=branch%3Amain)
[![Лицензия](https://img.shields.io/github/license/disapkid/spbu_proj?label=License&color=blue)](LICENSE)

Веб-приложение для подачи заявок на премирование. Интерфейс работает с Go API на одном адресе. HTTP API поддерживает регистрацию, проверку доступности логина, вход по логину и паролю, профиль пользователя и загрузку аватара, подачу и редактирование заявки, изменение статуса заявки администратором, список заявок с фильтром и загрузку подтверждающих документов при подаче.

## Запуск приложения

Из корня проекта при запущенном Docker выполните:

```sh
docker-compose up --build --wait
```

Откройте [личный кабинет](http://127.0.0.1:8080/), зарегистрируйтесь и войдите по логину и паролю. При установленном плагине Compose используйте `docker compose` вместо `docker-compose`.

В разделе «Новая заявка» нажмите «+ Добавить достижение», найдите категорию по коду или словам и заполните описание. Для следующего достижения снова нажмите «+». В каждой карточке можно свернуть и развернуть «Описание» без потери текста. Удаление достижения нужно подтвердить в отдельном окне.

Нажмите «Сохранить черновик», чтобы продолжить работу позже. Для каждой учётной записи в этом браузере хранится один черновик. Очистка данных сайта удалит его.

Отправка из новой формы пока недоступна. Через API по-прежнему можно подать заявку с общим названием, описанием и вложениями.

Для просмотра файлов откройте [консоль Silo](http://127.0.0.1:9001/). S3 API доступен на `http://127.0.0.1:9000`. В инструкции по разработке описаны [вход в Silo](memory-bank/playbook.md#доступ-к-silo) и [подключение SQLite к DBeaver](memory-bank/playbook.md#sqlite-в-dbeaver).

Чтобы войти, отправьте в `POST /api/v1/auth/login` JSON с полями `login` и `password`. Для запроса профиля сохраните `userId` и `token` из ответа в переменных `SPBU_USER_ID` и `SPBU_SESSION_TOKEN`. Токен действует семь суток.

```sh
curl -H "Authorization: Bearer ${SPBU_SESSION_TOKEN}" \
  -G --data-urlencode "userId=${SPBU_USER_ID}" http://127.0.0.1:8080/api/v1/personal-data
```

Чтобы установить или заменить аватар, передайте PNG или JPEG размером до 40 МБ (40 000 000 байт включительно). При успешной загрузке сервер возвращает `204`. По тому же адресу авторизованный `GET` возвращает текущий аватар в формате PNG или JPEG. Если пользователь ещё не загружал аватар, ответ — `204`.

```sh
curl -X PUT -H "Authorization: Bearer ${SPBU_SESSION_TOKEN}" \
  -F 'avatar=@photo.jpg' \
  "http://127.0.0.1:8080/api/v1/personal-data/avatar?userId=${SPBU_USER_ID}"
```

При подаче заявки через `PUT /api/v1/applications` сервер определяет роль по Bearer-токену. Для администратора возвращается `409` с сообщением «Администратор не может подать заявку».

### Скачать вложение заявки

Возьмите номер заявки из `id`, а идентификатор файла — из `documents[].id` в ответе API. Скачать файл может автор заявки или администратор. Например, для заявки 12 и файла 34:

```sh
curl --fail -H "Authorization: Bearer ${SPBU_SESSION_TOKEN}" \
  'http://127.0.0.1:8080/api/v1/applications/12/documents/34' -o attachment.pdf
```

Ответ содержит байты файла и заголовок `Content-Disposition` с исходным именем. Путь после `-o` задаёт имя локальной копии.

Ошибки скачивания возвращаются в JSON с полем `message`.

| Код | Когда возвращается |
|---|---|
| `400` | Некорректный номер заявки или идентификатор документа. |
| `401` | Bearer-токен отсутствует, недействителен или просрочен. |
| `404` | Заявка недоступна пользователю, в ней нет такого вложения или файл отсутствует в S3. |
| `500` | Внутренняя ошибка при обращении к базе или открытии файла в хранилище. |

Команды сборки и запуска описаны в [Memory Bank](memory-bank/playbook.md). Устройство клиентской части описано в [архитектуре](memory-bank/architecture.md).
