# Price Monitor Service

Go-приложение для мониторинга цен SMS-провайдеров. Анализирует цены по магазину, сравнивает с матрицей цен и выдаёт рекомендации. Поддерживает автоматизацию по расписанию и HTTP API.

## Запуск

Скопируй `.env.example` в `.env`, заполни переменные. Запусти бинарник или `docker-compose up`.

## Endpoints

- `GET /` — UI
- `GET /health` — healthcheck
- `GET /api/countries` — страны (из DATA_API)
- `GET /api/services` — сервисы (из DATA_API)
- `POST /api/analyze` — анализ цен (body: `{"country":"...","service":"..."}`)
- `GET /api/currency-status` — статус курса валют
