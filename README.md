Currency Converter (Go, chi)
Небольшой REST-сервис для конвертации валют. Возвращает список доступных валют и считает конвертацию суммы по актуальному курсу (источник — Frankfurter).

Что делает проект
Отдаёт отсортированный список валют (code, name).
Конвертирует сумму из одной валюты в другую с округлением до 2 знаков.
Валидирует ввод: amount — до 9 цифр в целой части; коды валют — три заглавные буквы.
Имеет health-эндпоинт и структурированное логирование запросов.

Технологии
Go 1.22+
chi v5 (роутер, middleware)
slog (структурные логи, опционально файл server.log)
Внешний источник курсов: Frankfurter API (https://api.frankfurter.app)

Архитектура
internal/api/handlers — тонкие хендлеры: читают вход, валидируют формат, вызывают сервис, мапят ошибки → HTTP.
internal/service — бизнес-логика: получение курсов у провайдера, расчёт result = amount * rate, округление до 2 знаков, сортировки, возможный кэш.
internal/rates — интеграция с Frankfurter (https://api.frankfurter.app), запросы и парсинг JSON.
internal/httpx — утилиты для JSON-ответов.
internal/router — сборка chi-роутера и middleware.
internal/logs — middleware структурного логирования (method, path, status, bytes, duration, request_id).

Дерево 
cmd/
  main.go
internal/
  api/handlers/
    handlers.go
    health.go
    currencies.go
    convert.go
  httpx/
    respond.go
  logs.go
  rates/
    provider.go
    frankfurter.go
  router/
    router.go
  service/
    service.go
