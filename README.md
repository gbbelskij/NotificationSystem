# Notification system API

## О проекте

Это проект для создания отложенных уведомлений, которые в указанное время прийдут от телеграм бота пользователю.

### Основные возможности
- Авторизация и аутентификация через JWT
- Хранение уведомелний и пользователей в Postgres
- Хранение и проверка токенов в Redis (черный список для логаута)
- CRUD операции с уведомлениями
- Доставка сообщений через Kafka
- Middleware для проверки авторизации
- Запуск Redis в Docker контейнере для кэширования и управления сессиями
- Работа с Telegram API


## Установка и запуск

```bash
git clone https://github.com/gbbelskij/NotifixationSystem
cd NotifixationSystem
docker-compose up --build
```

### Предварительные требования
- Go 1.20+
- Docker и Docker Compose

