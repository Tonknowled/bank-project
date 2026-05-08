# Bank API на Go

REST API для банковского сервиса с поддержкой JWT, карт, кредитов и платежей.

## Как запустить

1. Установите PostgreSQL и создайте базу данных `bankdb`.
2. Настройте файл `.env` с параметрами подключения к БД.
3. Установите Go и выполните `go mod download`.
4. Запустите сервер: `go run cmd/main/main.go`.

## API Эндпоинты

- `POST /register` — регистрация
- `POST /login` — получение JWT
- `POST /api/accounts` — создать счёт
- `POST /api/cards` — выпустить карту
- `POST /api/credits` — оформить кредит
- ... и другие

## Технологии

Go, PostgreSQL, JWT, bcrypt, HMAC-SHA256
