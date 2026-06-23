# Coupon Seckill Order Service Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a runnable Go coupon seckill service with Gin APIs, Redis Lua atomic reservation, Redis Stream async order creation, MySQL persistence, tests, and Docker Compose.

**Architecture:** A single Go process exposes REST APIs and runs a background Stream worker. Redis performs the atomic high-concurrency gate; MySQL persists final campaign and order state with transaction and unique-index idempotency.

**Tech Stack:** Go, Gin, MySQL, Redis, Lua, Redis Stream, Docker Compose, `database/sql`.

---

### Task 1: Project Skeleton and Domain Types

**Files:**
- Create: `go.mod`
- Create: `internal/model/model.go`
- Create: `internal/config/config.go`

- [x] **Step 1: Write domain and config tests first**

Use `go test ./...` and expect compile failure before implementation files exist.

- [x] **Step 2: Add minimal module, config, and domain structs**

Define campaigns, orders, seckill result errors, and environment configuration.

- [x] **Step 3: Run tests**

Run: `go test ./...`
Expected: package discovery succeeds once implementation exists.

### Task 2: Redis Lua Seckill Service

**Files:**
- Create: `internal/seckill/service.go`
- Create: `internal/seckill/service_test.go`

- [x] **Step 1: Write failing tests**

Test successful reservation, duplicate reservation, and out-of-stock behavior through a fake Redis script executor.

- [x] **Step 2: Implement minimal service**

Load and run the Lua script through go-redis, mapping script return values to stable domain errors.

- [x] **Step 3: Run tests**

Run: `go test ./internal/seckill`
Expected: PASS.

### Task 3: MySQL Repository

**Files:**
- Create: `internal/repo/mysql.go`
- Create: `migrations/001_init.sql`

- [x] **Step 1: Add repository interfaces and SQL implementation**

Implement campaign create/get/preheat lookup, order create, query methods, and transactional order creation with conditional stock deduction.

- [x] **Step 2: Add migration SQL**

Create `campaigns` and `orders` tables with required indexes.

### Task 4: Stream Worker

**Files:**
- Create: `internal/worker/order_worker.go`
- Create: `internal/worker/order_worker_test.go`

- [x] **Step 1: Write failing duplicate-consumption test**

Verify the worker calls idempotent order creation and ACKs duplicate messages as successful.

- [x] **Step 2: Implement worker**

Use Redis Stream Consumer Group with normal reads and Pending claim/retry loop helpers.

- [x] **Step 3: Run tests**

Run: `go test ./internal/worker`
Expected: PASS.

### Task 5: Gin HTTP API

**Files:**
- Create: `internal/httpapi/router.go`
- Create: `internal/httpapi/router_test.go`

- [x] **Step 1: Write failing httptest coverage**

Verify health, campaign creation, and seckill duplicate/out-of-stock mapping.

- [x] **Step 2: Implement handlers**

Wire repository and seckill service interfaces into Gin routes.

- [x] **Step 3: Run tests**

Run: `go test ./internal/httpapi`
Expected: PASS.

### Task 6: Entrypoint, Docker, and README

**Files:**
- Create: `cmd/server/main.go`
- Create: `Dockerfile`
- Create: `docker-compose.yml`
- Create: `README.md`

- [x] **Step 1: Implement server bootstrap**

Connect MySQL and Redis, run migration file on startup for demo convenience, wire router and worker.

- [x] **Step 2: Add Docker Compose**

Define `app`, `mysql`, and `redis` services.

- [x] **Step 3: Add README**

Document startup, API examples, tests, and interview talking points.

### Task 7: Verification

- [x] **Step 1: Run unit tests**

Run: `go test ./...`
Expected: PASS.

- [x] **Step 2: Build app**

Run: `go build ./cmd/server`
Expected: PASS.
