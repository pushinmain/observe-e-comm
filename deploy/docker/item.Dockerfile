FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o item-service ./cmd/item/

FROM alpine:latest

COPY --from=builder /app/item-service .

COPY --from=builder /app/config ./config

EXPOSE 8081

CMD ["./item-service"]
