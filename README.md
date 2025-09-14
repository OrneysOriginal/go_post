# Order Service

Микросервис для обработки и управления заказами, построенный на основе Domain-Driven Design (DDD) с использованием Go, PostgreSQL, Kafka и Docker.

## 🏗️ Архитектура

Проект следует принципам Domain-Driven Design с четким разделением на слои:

- **Domain Layer**: Бизнес-логика и модели предметной области
- **Application Layer**: Координация работы доменных объектов  
- **Infrastructure Layer**: Реализация репозиториев, внешних сервисов
- **Interfaces Layer**: HTTP API и веб-интерфейс

## ✨ Функциональность

- ✅ Прием заказов через HTTP API
- ✅ Асинхронная обработка заказов через Kafka
- ✅ Хранение данных в PostgreSQL
- ✅ In-memory кэширование для быстрого доступа
- ✅ Веб-интерфейс для просмотра заказов
- ✅ Автоматические миграции базы данных
- ✅ Валидация данных заказов
- ✅ Обработка ошибок и повторные попытки

## 🛠️ Технологический стек

- **Backend**: Go 1.23+
- **Database**: PostgreSQL 14+
- **Message Broker**: Apache Kafka + Zookeeper
- **Containerization**: Docker, Docker Compose
- **HTTP Router**: Gorilla Mux
- **ORM**: SQLX для работы с PostgreSQL
- **Миграции**: Golang Migrate

## 🚀 Быстрый старт

### Предварительные требования

- Docker и Docker Compose
- Go 1.23+ (для локальной разработки)

### Запуск приложения

1. Клонируйте репозиторий:
```bash
git clone go_post
```
2. Запустите docker compose:
```bash
docker-compose up -d
```
