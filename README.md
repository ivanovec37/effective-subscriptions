# Effective Subscriptions API

Сервис для агрегации данных об онлайн-подписках пользователей.

## Технологии

- Go 1.22, Gin, sqlx, PostgreSQL
- Swagger-документация
- Логирование (zap)
- Конфигурация через `.env` / `config.yaml`
- Запуск через Docker Compose

## Запуск

### Через Docker Compose (рекомендуется)

```bash
docker-compose up --build
