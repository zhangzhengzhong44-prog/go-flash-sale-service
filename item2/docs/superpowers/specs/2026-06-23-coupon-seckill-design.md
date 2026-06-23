# Coupon Seckill Order Service Design

## Goal

Build a runnable interview-friendly high-concurrency coupon seckill order service using Go, Gin, MySQL, Redis, Lua, Redis Stream, and Docker Compose.

## Scope

The service supports campaign creation, Redis stock preheating, limited coupon seckill, asynchronous order creation, and order queries. It demonstrates one-user-one-order, Redis-side atomic stock deduction, Redis Stream based async processing, MySQL transaction consistency, duplicate message idempotency, Pending message retry, indexes, tests, and local Docker startup.

## Architecture

The application is a single Go service with clear internal packages:

- `cmd/server`: process entrypoint.
- `internal/config`: environment-based configuration.
- `internal/httpapi`: Gin routes and request/response handling.
- `internal/model`: shared domain structs and errors.
- `internal/repo`: MySQL repositories and schema-facing logic.
- `internal/seckill`: Redis Lua script and seckill service.
- `internal/worker`: Redis Stream order consumer.

Redis is the concurrency gate. The Lua script checks stock, rejects duplicate users, decrements stock, marks the user, and appends an order message to a Redis Stream in one atomic operation. MySQL is the final source of truth. The worker consumes Stream messages and creates orders in a transaction using a `(user_id, campaign_id)` unique index and conditional campaign stock deduction.

## REST API

- `GET /health`
- `POST /api/campaigns`
- `POST /api/campaigns/:id/preheat`
- `POST /api/campaigns/:id/seckill`
- `GET /api/orders/:id`
- `GET /api/users/:userID/orders`

## Data Model

`campaigns` stores campaign metadata and database stock. Useful indexes cover status/time queries.

`orders` stores coupon orders. A unique index on `(user_id, campaign_id)` enforces one-user-one-order and makes duplicate Stream processing idempotent. Extra indexes support campaign and user order queries.

## Error Handling

The API returns stable text codes such as `stock_not_preheated`, `out_of_stock`, `duplicate_order`, and `processing`. The worker treats duplicate order inserts as successful idempotent processing and ACKs those messages.

## Testing

Unit tests cover:

- Insufficient stock rejection.
- Duplicate seckill rejection.
- Successful Redis stock deduction and Stream enqueue behavior.
- Duplicate order message consumption.
- Conditional MySQL stock decrement.
- HTTP handlers through `httptest`.

Tests avoid requiring Docker by using fakes around narrow interfaces. Docker Compose remains available for full local integration runs.

## Runbook

`docker compose up --build` starts MySQL, Redis, and the app. `go test ./...` runs the test suite.
