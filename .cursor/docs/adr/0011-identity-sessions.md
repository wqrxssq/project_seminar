# 0011. Сессии identity: OTP, refresh, устройства

- Статус: accepted
- Дата: 2026-12-20

## Контекст и проблема

R2 включает вход по телефону. `docs/c4.md` фиксирует агрегаты User, Session, Device, SMS как внешний канал и access JWT на 15 минут, который gateway проверяет без вызова identity. OpenAPI уже описывает пять операций тега `auth`. Нужны правила OTP, хранения секретов, ротации refresh и привязки logout к текущей сессии. SRS канал регистрации не задаёт; черновик контракта — телефон и одноразовый код. Платный SMS-провайдер не подключаем.

## Рассмотренные варианты

1. Хранить OTP и refresh в открытом виде — утечка базы сразу даёт вход.
2. Класть session id только на сервер и на каждый запрос ходить в identity — противоречит c4.
3. Refresh без ротации — украденный refresh живёт до истечения.
4. Logout всех сессий пользователя — контракт говорит «текущая сессия».
5. HMAC OTP, SHA-256 refresh, ротация refresh, claim `sid` в access JWT, log SMS-адаптер за портом.

## Решение

Выбран вариант 5.

- Телефон — E.164, идентичность пользователя. Первый успешный ввод кода создаёт User.
- OTP: 6 цифр из CSPRNG, TTL 5 минут, не больше 5 неверных попыток, cooldown 60 с, не больше 5 отправок за 15 минут. В базе HMAC-SHA256 с `OTP_PEPPER`. Код одноразовый.
- Access JWT: EdDSA, 15 минут, claims `iss`/`sub`/`sid`/`iat`/`exp`. Gateway проверяет подпись сам. Stub `IssueAccessToken` без `sid` остаётся для изолированных тестов R1.3.
- Refresh: 32 случайных байта, в базе SHA-256. Каждое обновление выдаёт новый refresh и гасит предыдущий. Повтор старого refresh отзывает сессию. Срок refresh — 30 суток.
- Logout отзывает только сессию из `sid`. Уже выданный access живёт до `exp`.
- Устройство: upsert по `(user_id, platform)`. Событие `device.changed` не шлём, пока нет notification.
- SMS: порт `SMSSender`. Без провайдера — адаптер `log`, который пишет код только в локальный лог (`dev sms dispatched`). Публичного API для чтения кода нет.

Новых библиотек нет: стек ADR 0005.

### Последствия

- Хорошо: секреты в базе не лежат открытым текстом; refresh reuse обнаруживается; logout не требует нового HTTP-поля.
- Плохо: после logout access ещё до 15 минут открывает защищённые маршруты; log-адаптер нельзя включать в проде; SMS остаётся restricted authenticator (NIST).

### Как проверяется

- Unit: неверный код, исчерпание попыток, ротация refresh, reuse, logout, невалидный телефон.
- Integration: UNIQUE телефона, CHECK платформы, hash refresh не равен plaintext.
- E2e: логин по коду из лога identity, сторис с продуктовым access, refresh, logout, device.

## Источники

- `docs/c4.md`
- `backend/api/openapi.yaml`
- https://cheatsheetseries.owasp.org/cheatsheets/Multifactor_Authentication_Cheat_Sheet.html
- NIST SP 800-63B-4
- ADR 0005, ADR 0008
