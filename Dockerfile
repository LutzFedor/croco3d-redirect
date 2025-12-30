# Используем многоэтапную сборку для оптимизации размера образа

# Этап 1: Сборка приложения
FROM golang:1.22-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем зависимости и исходный код
COPY go.mod ./
RUN go mod download

COPY . .

# Собираем бинарный файл
RUN CGO_ENABLED=0 GOOS=linux go build -o redirect-server .

# Этап 2: Финальный образ
FROM alpine:latest

# Копируем бинарный файл из этапа сборки
COPY --from=builder /app/redirect-server /app/redirect-server

# Устанавливаем рабочую директорию
WORKDIR /app

# Экспонируем порт 80
EXPOSE 80

# Запускаем приложение
CMD ["./redirect-server"]