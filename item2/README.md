# High-Concurrency Coupon Seckill Order Service

Interview-friendly coupon seckill order service built with Go, Gin, MySQL, Redis, Lua, Redis Stream, and Docker Compose.

## Features

- Campaign creation, stock preheating, limited coupon seckill, and order query REST APIs.
- Redis Lua atomically checks stock, prevents duplicate purchase, decrements stock, and pushes order messages to Redis Stream.
- Redis Stream Consumer Group asynchronously creates orders.
- MySQL transaction creates the order and conditionally decrements campaign stock.
- `(user_id, campaign_id)` unique index guarantees one-user-one-order and duplicate-message idempotency.
- Pending Stream messages are claimed and retried after worker interruption.
- Unit tests and `httptest` cover key paths.
- A lightweight separated static frontend lives in `web/`.

## Project Layout

```text
cmd/server               Go server entrypoint
internal/httpapi         Gin routes and CORS
internal/seckill         Redis Lua seckill service
internal/worker          Redis Stream order worker
internal/repo            MySQL repository and transactions
migrations               SQL schema for review
web                      Separated static frontend
```

## Backend Quick Start

```bash
docker compose up --build
```

Health check:

```bash
curl http://localhost:8080/health
```

Create campaign:

```bash
curl -X POST http://localhost:8080/api/campaigns \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"618 coupon\",\"stock\":10}"
```

Preheat stock:

```bash
curl -X POST http://localhost:8080/api/campaigns/1/preheat
```

Seckill:

```bash
curl -X POST http://localhost:8080/api/campaigns/1/seckill \
  -H "Content-Type: application/json" \
  -d "{\"user_id\":1001}"
```

Query orders:

```bash
curl http://localhost:8080/api/users/1001/orders
```

## Frontend

The frontend is intentionally separated from the Go backend. It is a static app under `web/` and calls the backend through REST APIs.

Open this file in a browser:

```text
web/index.html
```

If you use Docker Compose, open:

```text
http://localhost:5173
```

Default backend URL:

```text
http://localhost:8080
```

You can edit the backend URL at the top of the page. The Gin backend includes a small CORS middleware so local static pages can call the API.

## Tests

```bash
go test ./...
```

Build in a non-git workspace:

```bash
go build -buildvcs=false ./cmd/server
```

## SQL Index Check

After connecting to MySQL:

```sql
EXPLAIN SELECT * FROM orders WHERE user_id = 1001 ORDER BY created_at DESC;
EXPLAIN SELECT * FROM orders WHERE campaign_id = 1;
```

## Interview Notes

The high-concurrency request path does not write MySQL directly. The API first reserves inventory through a Redis Lua script, which avoids race conditions caused by multiple Redis commands and prevents overselling at the cache layer.

After Lua succeeds, it writes an order message into Redis Stream and the API returns `processing`. A background Consumer Group reads the Stream, creates the order in MySQL, and decrements database stock with `UPDATE campaigns SET stock = stock - 1 WHERE id = ? AND stock > 0`.

MySQL remains the final source of truth. The `(user_id, campaign_id)` unique index enforces one-user-one-order and makes repeated Stream delivery idempotent. Pending messages are periodically claimed and retried, so worker crashes do not silently lose order messages.
