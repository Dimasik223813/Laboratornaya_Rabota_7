FROM golang:1.25-alpine AS builder

WORKDIR /app

# Устанавливаем необходимые инструменты
RUN apk add --no-cache git

# Копируем go.mod и go.sum
COPY go.mod go.sum ./

# Скачиваем зависимости
RUN go mod download

# Копируем весь код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Копируем бинарный файл из билдера
COPY --from=builder /app/main .

# Копируем файлы окружения (если нужны)
COPY --from=builder /app/.env* ./

EXPOSE 8080

CMD ["./main"]