# 0018. Профиль APP_ENV: local/dev и production

- Статус: accepted
- Дата: 2026-12-25

## Контекст и проблема

Локальный compose держит черновые секреты и отладочные ручки: draft JWT, пароли Postgres `*-draft`, `OTP_PEPPER=identity-otp-draft`, ключи RustFS и `*_STUB_DEBUG=true`. Это нужно e2e. Тот же набор на стенде открыл бы debug HTTP и подпись токенов известным ключом. R9.4 требует профиль не-dev, который не стартует с этими значениями. Настоящих прод-секретов в репозитории нет. Kubernetes — H5.

Исследование 2026-12-25: в Go-сервисах режим обычно читают из `APP_ENV`, неизвестное имя отвергают, в production проверяют секреты на старте и в ошибке называют переменную, не значение.

## Рассмотренные варианты

1. Отдельный compose-файл production — дублирует стек и не защищает процесс, если переменные скопировали с local.
2. Проверять секреты в каждом сервисе своим кодом — разъедется список draft-значений.
3. Один `APP_ENV` и общая проверка в `platform/profile`.

## Решение

Выбран вариант 3.

- `APP_ENV`: пустое значение, `local` и `dev` — разработка. `production` — не-dev. Другое имя — отказ старта.
- В production процесс не стартует, если истинен любой `*_STUB_DEBUG` или если `JWT_PRIVATE_KEY`, `JWT_PUBLIC_KEY`, пароль в `DATABASE_URL` / `POSTGRES_PASSWORD`, `OTP_PEPPER`, `S3_ACCESS_KEY` или `S3_SECRET_KEY` совпадают с известными draft-значениями compose.
- Проверка живёт в `platform/profile`. Её зовут `process.Main` и `Run` каждого сервиса. Подкоманда `healthcheck` её не вызывает.
- Локальный compose ставит `APP_ENV=local` и оставляет draft-секреты и stub debug.
- Живые SMS, store и push в этом ADR не требуются: это пункты P.
- Новых библиотек нет.

### Последствия

- Хорошо: e2e не меняется; стенд не поднимется на compose-черновиках; список draft-значений один.
- Плохо: стенд должен задать свои секреты до первого запуска; смена draft-значения в compose требует правки `platform/profile`.

### Как проверяется

- Unit: draft и `*_STUB_DEBUG=true` отвергаются при `APP_ENV=production`; те же значения принимаются при пустом `APP_ENV`, `local` и `dev`.
- Compose: `APP_ENV=local`, draft-секреты и stub debug на месте.
- `make -C backend up migrate ping e2e` остаётся зелёным.

## Источники

- `.cursor/plans/roadmap.md` R9.4
- ADR 0011, ADR 0017
- `backend/docker-compose.yml`
