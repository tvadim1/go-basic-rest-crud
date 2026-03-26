FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
# Копируем весь исходный код проекта в /app
COPY . .
# Компилируем Go в бинарник с именем "server"
RUN go build -o server ./cmd/api/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 8080
# Команда запуска при старте контейнера
CMD ["./server"]