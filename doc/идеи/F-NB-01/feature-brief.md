# Feature brief — Notebook API: delete + search

## Контекст

`notebook` — минимальный in-memory Go HTTP-сервис. Сейчас умеет:
- `GET /healthz` → `ok`;
- `GET /api/notes` → JSON-массив;
- `POST /api/notes` `{"text":"..."}` → 201 + созданная заметка.

Проект используется как маленький greenfield-полигон: backend-only, без UI,
без БД, без внешних зависимостей. Цель — проверить, что новый проект с полным
detector-контуром проходит path-1 от создания до s24.

## Проблема

Сервис позволяет только добавлять и смотреть заметки. Нельзя удалить заметку
и нельзя быстро найти нужную по тексту; нет контрактных тестов на ошибки
входа. Это делает проект неудобным и не даёт проверить negative-path
сценарии.

## Пользователь и сценарии

Пользователь — разработчик/тестировщик, который работает с API через curl.

1. Создаёт заметку.
2. Получает список всех заметок.
3. Ищет заметки по подстроке (case-insensitive).
4. Удаляет заметку по id.
5. Получает понятную ошибку на пустой текст, неизвестный id и неверный метод.

## Goals

- `DELETE /api/notes/{id}`:
  - существующий id → `204 No Content`, заметка исчезает из списка;
  - неизвестный id → `404` + JSON error envelope;
  - повторное удаление → `404`.
- `GET /api/notes?q=<text>`:
  - без `q` → все заметки;
  - с `q` → только заметки, где `text` содержит `q` без учёта регистра;
  - пустой `q` → все заметки;
  - специальные символы не ломают запрос.
- `POST /api/notes`:
  - пустой/пробельный `text` → `400` + JSON error envelope;
  - валидный текст → `201`.
- Все JSON-ответы имеют `Content-Type: application/json`.
- In-memory store потокобезопасен (`-race`).
- `/healthz` остаётся `200 ok`.

## Non-goals

- Персистентность/БД.
- Авторизация, мультипользовательность.
- UI, дизайн-система, мобильная проба.
- Пагинация, сортировка, теги, вложения.
- Push в primary/main.

## API contract

### POST /api/notes

Request:
```json
{"text":"купить хлеб"}
```
Responses:
- `201` `{"id":1,"text":"купить хлеб"}`
- `400` `{"error":"text required"}`

### GET /api/notes

- `200` `[{"id":1,"text":"купить хлеб"}]`
- `200` `[]` для пустого store
- `GET /api/notes?q=хлеб` → подмножество
- query case-insensitive: `?q=ХЛЕБ` находит `хлеб`

### DELETE /api/notes/{id}

- `204` без тела
- `404` `{"error":"note not found"}`
- нечисловой id → `400` `{"error":"invalid id"}`

### Ошибки

Единый JSON: `{"error":"<code>"}`; HTTP-статус соответствует смыслу.
Никаких `text/plain` для API-ошибок.

## Invariants (s06 contract)

These must be mirrored into the s06 result `invariants[]` and `audit/invariants.yaml`:

- `INV-API-HEALTH` — `/healthz` returns 200 + JSON identity (`status=ok`,
  `build_ref`/`commit` full 40hex in image, `image_digest`). Enforcement:
  `cmd:go test -count=1 ./... -run TestNotesLifecycle` (+ `TestHealthzIdentity`).
- `INV-API-TEXT-REQUIRED` — blank/whitespace text is rejected with 400 and does
  not create a note. Enforcement:
  `cmd:go test -count=1 ./... -run TestCreateRequiresText`.

## Project/feature identity

- `feature_id`: `F-NB-01`
- `feature_dir`: `doc/идеи/F-NB-01`
- `feature_brief_path`: `doc/идеи/F-NB-01/feature-brief.md`
- `platform`: `web` (canon enum), `feature_profile=backend` (skips UI/design/mobile)
- `design_bundle`: `none` (no design steps)
- entry point: `after_s01`

## Acceptance criteria

- [ ] AC-1: create + list lifecycle работает.
- [ ] AC-2: пустой/пробельный текст → 400, заметка не создаётся.
- [ ] AC-3: delete существующей заметки → 204, list её не содержит.
- [ ] AC-4: delete неизвестной/повторной → 404, store не меняется.
- [ ] AC-5: search по подстроке case-insensitive; пустой q → все.
- [ ] AC-6: все API-ответы `application/json`, кроме 204.
- [ ] AC-7: `go test -race ./...` зелёный, включая конкурентный тест delete/list.
- [ ] AC-8: `/healthz` 200 + JSON identity (`status`, `build_ref`/`commit` full
  40hex in image, `image_digest`); `TestHealthzIdentity`.

## Test plan

- Unit/handler tests в `main_test.go`:
  - `TestNotesLifecycle` (существующий);
  - `TestCreateRequiresText`;
  - `TestDeleteNote`;
  - `TestDeleteUnknown`;
  - `TestSearchCaseInsensitive`;
  - `TestContentType`;
  - `TestMethodNotAllowed`;
  - `TestDeleteConcurrent` + `-race`;
  - `TestSearchSpecialChars` (quotes, slash, Cyrillic case);
  - `TestDeleteInvalidID` / empty id / extra slash;
  - `TestListEmptyIsArray` (`[]`, not `null`);
- `go test -race ./...`.
- Canary: seed удаляет проверку текста / ломает health; детектор `go test` падает.
- Red-team: negative-path (id, q, method, JSON), concurrency, error envelope.
- s24: `regression.json` with `applicable:false` (backend-only, no design waves).

## Risks

- In-memory store: потеря данных при рестарте — принято для теста.
- `q` с Unicode/регистром: использовать `strings.Contains(strings.ToLower(...))`.
- ID после удаления не переиспользуется.
- Ошибка парсинга id не должна давать 500.
- Нельзя менять контракт существующих `POST`/`GET` без тестов.

## Definition of done

- AC-1…AC-8 подтверждены тестами.
- `go test -race ./...` зелёный.
- canaries/fault-catalog/invariants зелёные.
- s22b red-team + s22c code-review accepted.
- s24 accepted; s45/s46 owner-skipped; отчёт с evidence.
