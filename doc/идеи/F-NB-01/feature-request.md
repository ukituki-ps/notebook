# Запрос: записная книжка (минимальный backend-проект)

Нужен маленький тестовый проект для проверки greenfield path-1 «с 0» без UI и без
долгих дизайн-этапов. Основа — существующий минимальный Go-сервис `notebook`.

## Что хотим получить

- API заметок: создать, получить список, удалить, найти по тексту.
- Валидация входа и предсказуемые HTTP-статусы.
- Никакой БД, авторизации, UI и мобильной пробы.
- Проект должен иметь полный detector-контур: canaries, fault-catalog,
  invariants, реальный исполнимый detector для DSN-гейта (без fake-заглушек),
  digest-pinned image.

## Границы

- Только stage/lab.
- Не трогать prod, старые стенды, DNS/TLS, чужие project/tenant.
- Не добавлять UI/DS/mobile; `platform=web` (canon enum), `feature_profile=backend`.
- Не делать push в primary/main.

## Критерий «проект создан правильно»

`bootstrap --verify` + `canary-run` + `fault-catalog-exec` +
`catalog-invariants` зелёные **до** запуска path-1, а path-1 проходит
s02–s24 (s01 пропущен, brief готов заранее) без ручных обходов.
