# observe-e-comm

## Observable go microservices template

## API-Gateway

- Traefik

## Services

Services follow `Clean Architecture` and `Go Standard Project Layout`

- Auth (JWT, Redis, Postgres --> user-db)
- Account (Postgres --> account-db)
- Order (Postgres --> user-db)
- Item (Postgres --> item-db)
- Payment (Postgres --> payment-db)
- Inventory (Postgres --> inventory-db)

## Observability Stack

- Traefik
- Metrics: Prometheus + Grafana Dashboard
- Tracing: Jaeger
- Kafka: Kafka-UI

## Architecture

 ![alt text](image.png)

## ToDo

- Setup Traefik, Prometheus, and Grafana
- Build and deploy `auth` + `item` services
- Implement `account`, `order`, `payment` services (REST)
- Implement event-driven flow with Kafka (sarama)
- Implement `inventory` (gRPC)
