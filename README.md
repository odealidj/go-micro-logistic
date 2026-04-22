# Go Microservices Logistics

A hands-on microservices project built with Go, demonstrating event-driven architecture, synchronous gRPC communication, and centralized observability.

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.25 |
| REST Framework | Echo v4 |
| Inter-service RPC | gRPC + Protocol Buffers |
| Message Broker | RabbitMQ (AMQP) |
| Database | PostgreSQL (DB-per-service pattern) |
| Cache | Redis |
| Auth | JWT (stateful via Redis) |
| ORM | GORM |
| Logging | Zap (structured JSON) |
| Observability | Grafana + Loki + Promtail |
| Container | Docker / Podman Compose |

## Services

| Service | Protocol | Port |
|---|---|---|
| API Gateway | HTTP (Reverse Proxy) | 8000 |
| User Service | HTTP + gRPC Server | 8081 / 50051 |
| Shipment Service | HTTP + gRPC Client | 8082 |
| Fleet Service | gRPC Server + RabbitMQ Consumer | 50052 |
| Tracking Service | HTTP + RabbitMQ Consumer | 8084 |
| Notification Service | RabbitMQ Consumer | — |

## Key Patterns

- **Clean Architecture** — Domain / Usecase / Delivery separation per service
- **DB-per-Service** — Each service owns its own PostgreSQL database
- **Event-Driven** — Shipment events published to RabbitMQ, consumed by Fleet, Tracking & Notification
- **Idempotent Consumers** — Duplicate message protection via DB unique constraints
- **Distributed Tracing** — `trace_id` propagated through HTTP headers → RabbitMQ headers → logs
- **Multi-Protocol Service** — User Service exposes both REST (public) and gRPC (internal)

## Running

```bash
# Start everything with Docker/Podman Compose
podman-compose up -d --build

# Or start infra only, then run services locally
make start-infra
go run cmd/gateway/main.go
go run cmd/user/main.go
go run cmd/shipment/main.go
# ...
```

## Observability

Logs are aggregated in **Grafana Loki**. Open `http://localhost:3000` and query by `trace_id`:

```logql
{job="promtail"} |= "req-<your-trace-id>"
```

## License

MIT
