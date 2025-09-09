FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o auth-service ./services/auth/cmd/app/

FROM alpine:latest

COPY --from=builder /app/services/auth/auth-service .

COPY --from=builder /app/services/auth/config ./config

EXPOSE 8080

CMD ["./auth-service"]