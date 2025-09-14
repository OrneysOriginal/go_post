# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Копируем файлы модулей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/app/

# Final stage
FROM alpine:3.18

# Устанавливаем необходимые пакеты
RUN apk add --no-cache postgresql-client

# Копируем бинарник из builder stage
COPY --from=builder /app/main /app/main

# Создаем директорию для статических файлов и копируем их
RUN mkdir -p /app/static
COPY --from=builder /app/internal/interfaces/http/static/ /app/static/

# Проверяем, что файлы скопированы правильно
RUN ls -la /app/static/

WORKDIR /app

EXPOSE 8080

# Запускаем приложение
CMD ["/app/main"]