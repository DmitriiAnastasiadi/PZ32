# Этап 1: Сборка приложения
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod .
COPY main.go .

RUN CGO_ENABLED=0 GOOS=linux go build -o tasks main.go

# Этап 2: Запуск приложения
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/tasks .

# Слушаем на порту, который передается через переменную окружения
EXPOSE 8082

# Команда запуска приложения
CMD ["./tasks"]
