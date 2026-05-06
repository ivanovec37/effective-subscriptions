FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Генерируем swagger-документацию (требуется swag)
RUN go install github.com/swaggo/swag/cmd/swag@latest && swag init -g cmd/server/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/server .
COPY --from=builder /app/internal/migration ./internal/migration
COPY config.yaml .env ./
EXPOSE 8080
CMD ["./server"]