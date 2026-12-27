# ExecPlan: показание с фото и отказ PDF

- Ветка: `feat/mobile-reading-photo`
- База: `master` @ `77a7bf5` (после wrap-up M7 #52). Не от `feat/platform-prod-profile` и не из стека R9.
- Шаг roadmap: M8
- Статус: done
- Требования: US-10, FR-10, NFR-3, NFR-13, NFR-15, `30-mobile.mdc`, OpenAPI `putReading`, `completeObject`, `getObject`

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Жилец сдаёт число, дату и фото JPG или PNG: на экране счётчика остаётся одна текущая запись месяца с тем же числом, датой и фото. Повтор того же месяца заменяет запись новым числом. Если к фото приложен PDF и сдача подтверждена, запись месяца не меняется и видна русская причина отказа формата. Файл больше 20 МБ или тип вне JPG, PNG и PDF тоже не сохраняется, и пользователь видит, какой запрет сработал. Поток picker / presigned PUT / completion / download берётся из M7, заново не строится. Живая видимость второй стороны ждёт приглашения M12: тест арендодателя мокает `GET`.

## Контекст

- M7 уже приложил JPEG на экране `/apartments/[apartmentId]/meters/[meterId]`: `pickPhoto`, `submitMonthReading`, `uploadAndComplete`, скачивание Blob. PDF на `pickPhoto` сейчас падает общим «Не получилось выбрать фото.» US-10 требует: PDF приложен как фото, сдача подтверждена, запись месяца на месте, виден отказ формата.
- Контракт: `PhotoIntent` — только `image/jpeg` | `image/png`, 1…20971520. PUT с `application/pdf` — `400`. Байты PDF после ложного JPEG intent — completion `rejected`, прежняя строка месяца на месте (`test_pdf_photo_keeps_previous_month_row`). Клиент не должен слать PUT, если выбран PDF: иначе пустой месяц мог бы уйти без фото или сервер отказал бы уже после intent.
- `pickDocument` M7 уже открывает JPEG/PNG/PDF и кладёт PDF в `PickedFile` (`allowPdf: true`). Экран показания для US-10 выбирает файл через `pickDocument`, не через новый picker. `pickPhoto` остаётся для галереи; чек и документ по-прежнему принимают PDF.
- Правила: серверные данные через TanStack Query; строки в `ru.json`; зона касания ≥ 44pt; тесты по роли и подписи; generated руками не править. Expo SDK 58: https://docs.expo.dev/versions/v58.0.0/sdk/document-picker/ (`~58.0.5`) и image-picker (`~58.0.10`). Web: системный диалог только после нажатия кнопки.
- Двухсторонняя US-10 «арендодатель видит то же фото» ждёт M12. Живой UI — одна сдающая сторона. Тест landlord мокает `GET` показания и `GET` объекта.
- UI-проверка: Expo web 390×844, уникальный телефон, OTP из `docker compose -p kvartirnik logs identity`. Живой picker: клик кнопки, затем File в скрытый `input[type=file]` через `DataTransfer` (`notes.md`). Скриншот обязателен, PNG читать самому. После проверки `docker compose -p kvartirnik down`, остановить Expo.
- Вне скоупа: M9–M13, M12, R9, roadmap `[x]`.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan этого пункта — проверка: файл на месте, шаги проверяемые.
- [x] 2. Экран показания выбирает JPEG/PNG/PDF через существующий `pickDocument`. PDF остаётся выбранным до подтверждения сдачи. На подтверждении PDF, размер > 20 МБ и чужой тип не вызывают PUT; видны разные русские причины. JPEG и PNG по-прежнему идут через M7 upload/completion/download. Строки в `ru.json`. Проверка: `pnpm -C mobile check`.
- [x] 3. Тесты RNTL: PNG сдаётся и фото видно; PDF после подтверждения не меняет текущую запись и показывает отказ формата; > 20 МБ и неизвестный тип показывают свой запрет; landlord видит число, дату и фото из мока `GET`; повтор месяца с новым числом оставляет одну запись; resident без нанимателя сдаёт с фото. Проверка: `pnpm -C mobile check`.
- [x] 4. Документация: `architecture.md`, `notes.md`. Roadmap M8 не отмечать.
- [x] 5. Стек `make -C backend up migrate ping`, Expo web 390×844. Живой сценарий: вход, JPEG или PNG → committed и фото на экране; затем PDF → подтверждение → прежняя запись на месте и отказ формата. Без сессии экран счётчика ведёт на вход. `pnpm -C mobile doctor:expo`, `export:web`. Бэкенд/compose не менялись — `make -C backend check`. После проверки стек и Expo остановить.

## Приёмка

- JPG и PNG принимаются: completion, на экране число, дата и фото.
- PDF приложен, сдача подтверждена: PUT показания нет, текущая запись месяца та же, видна причина отказа PDF.
- Файл > 20 МБ и тип вне JPG/PNG/PDF не сохраняются; текст называет сработавший запрет.
- Повтор того же месяца — одна текущая запись с новым числом.
- Resident без нанимателя сдаёт. Landlord при tenant форму не видит и рисует `GET`, включая фото.
- Скриншот Expo web 390×844: PNG показывает сохранённое фото и/или отказ PDF. Snapshot без PNG недостаточно.

## Progress

- [x] 2026-12-25 21:14 — ресёрч: M7 picker/upload, экран показания, US-10/NFR-15, metering PDF `400`, Expo SDK 58 document-picker. Ветка `feat/mobile-reading-photo` от `master` @ 77a7bf5.
- [x] 2026-12-25 21:20 — шаг 1, ExecPlan на месте.
- [x] 2026-12-25 21:28 — шаг 2: экран зовёт `pickDocument`, PDF отказывается на сдаче, строки NFR-15 в `ru.json`. `pnpm -C mobile check` 67 тестов.
- [x] 2026-12-25 21:35 — шаг 3: PNG, отказ PDF, размер/тип, landlord с фото, повтор месяца, resident с JPEG. `pnpm -C mobile check` 78 тестов.
- [x] 2026-12-25 21:38 — шаг 4: `architecture.md` и `notes.md`. Roadmap M8 не отмечен.
- [x] 2026-12-25 21:31 — шаг 5: живой Expo web 390×844. JPEG 121 и PNG 122 с фото на экране; PDF при сдаче оставил 122 и показал отказ; без сессии `/sign-in`. `pnpm -C mobile check` 78, `doctor:expo` 20/20, `export:web`, `make -C backend check`. Стек и Expo остановлены. Roadmap M8 не отмечен.
- [x] 2026-12-25 21:53 — verifier: `waitForCommittedReading` ждёт `photo_object_id` и число из PUT. Мок GET держит прежнюю committed-строку. Живой UI: PNG 122, без reload JPEG 130 с новым фото, PDF оставил 130. `pnpm -C mobile check` 79, `doctor:expo` 20/20. Стек и Expo остановлены. Roadmap M8 не отмечен.

## Surprises & Discoveries

- Тома после R9 держали billing `schema_migrations=3`, а `master` знает только 1–2. `migrate` упал, пока стек не пересоздали через `down -v`.
- `browser_click` на кнопках Expo web после первого picker только фокусировал элемент. Сдачу и повторный picker вызывали через React `onClick`.
- JPEG 1×1 на превью 240 pt почти не виден. Доказательство фото — PNG 96×96.
- Verifier: `waitForCommittedReading` принимал любой committed GET. Повтор месяца с фото отдаёт старое число, пока `object.committed` не сменит строку.

## Decision Log

- 2026-12-25 — экран показания выбирает файл через существующий `pickDocument` (JPEG/PNG/PDF): иначе PDF нельзя приложить, и US-10 «прикладывают PDF, сдача подтверждается» на UI не воспроизводится. Image picker галереи PDF не показывает. Новый picker не пишем.
- 2026-12-25 — отказ PDF срабатывает на подтверждении сдачи, не в момент выбора: так требует US-10. PUT при PDF не уходит, запись месяца не трогаем.
- 2026-12-25 — живая двухсторонняя видимость фото ждёт M12; тест landlord мокает `GET`.

## Outcomes & Retrospective

Сделано: экран показания выбирает JPEG/PNG/PDF через M7 `pickDocument`; JPEG и PNG уходят в существующий upload/completion; PDF, >20 МБ и чужой тип отказываются на сдаче без PUT; русские причины в `ru.json`. После completion клиент ждёт GET с тем же `photo_object_id` и числом, что вернул PUT: повтор месяца не оставляет старую строку. Тесты закрывают PNG, отказ PDF с сохранением месяца и на пустом месяце, размер/тип, landlord `GET` с фото, повтор месяца и resident. Живой UI: PNG 122, без reload JPEG 130 с новым фото, PDF оставил 130. Двухсторонняя видимость ждёт M12. Roadmap M8 не отмечен до merge. PR: https://github.com/wqrxssq/project_seminar/pull/60. Verifier PASS.
