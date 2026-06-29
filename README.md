# Subscription Aggregator

REST-сервис для хранения и агрегации данных об онлайн-подписках пользователей.

## Стек

- Go
- PostgreSQL
- Docker Compose
- OpenAPI 3.0

## Запуск

1. Скопировать `.env.example` в `.env`.
2. Выполнить `docker compose up --build`.

Сервис будет доступен на `http://localhost:8080`.
Swagger UI будет доступен на `http://localhost:8081`.

## API

- `GET /api/v1/subscriptions`
- `POST /api/v1/subscriptions`
- `GET /api/v1/subscriptions/{id}`
- `PUT /api/v1/subscriptions/{id}`
- `DELETE /api/v1/subscriptions/{id}`
- `GET /api/v1/subscriptions/summary`

Swagger-файл: `http://localhost:8080/swagger/openapi.yaml`

## Пример запроса

```json
{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025"
}
```
