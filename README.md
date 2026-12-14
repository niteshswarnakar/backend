# Concert Ticket Booking System

A high-concurrency concert ticket booking backend (Go + Echo + GORM + PostgreSQL) and frontend (React + TypeScript) engineered to prevent double-booking under race conditions, support temporary seat holds with instant release or background expiration, and scale to high-traffic event drops.

---

## Current Implementation & Progress

### 1. Core Booking & Seat Lifecycle

- **Event & Seat Management:** Creating an event automatically generates seats partitioned by ticket tiers with fixed USD pricing:
  - **VIP:** `$100`
  - **Front Row:** `$50`
  - **GA (General Admission):** `$10`
- **Temporary Seat Hold (`6 minutes`):** Creating a booking places selected seats on a 6-minute temporary hold (`PENDING_PAYMENT`) so concurrent users cannot claim them while checkout is in progress.
- **Dynamic Seat Updates:** Supports adding seats (`POST /bookings/:id/seats`) and removing seats (`DELETE /bookings/:id/seats/:seat_id`) with automatic total price recalculation.
- **Instant Cancellation / Release (`DELETE /api/v1/bookings/:id`):** Users can explicitly cancel an active hold (via _"Cancel Hold & Exit"_ in the UI), immediately releasing held seats back to `AVAILABLE` without waiting for the 6-minute timer to expire.

### 2. Payment & Expiry Automation

- **Simulated Payment Processing:**
  - **Valid card:** Confirms the booking (`CONFIRMED`), transitions seats to `SOLD`, and records transaction references.
  - **Declined card (`0000`):** Marks the booking `FAILED`, releases held seats immediately back to `AVAILABLE`, and records the failure audit.
- **Background Sweeper:** A continuous worker goroutine scans for stale `PENDING_PAYMENT` bookings past their hold window and safely expires them, releasing held seats back to `AVAILABLE`.

### 3. Concurrency, Error Handling & Build Status - Optimistic Locking (Atomic)

- **Lock-Order Alignment:** Both payment completion and booking expiration acquire locks in a strict, identical sequence (**Booking row first -> Seats**) to eliminate deadlocks when payment confirmation and hold expiration race.
- **State Guards & Conflict Responses:** Explicit state guards prevent double-booking, invalid state transitions, or orphaned payments; concurrency conflicts and timeouts cleanly return `409 Conflict`, prompting the client to refresh availability.
- **Repository Health:** Clean working tree on `main`, `go vet` and all tests passing with zero compiler or lint errors, and the OpenAPI specification kept up to date.

---

## Functional Requirements & Domain Rules

- **Ticket Catalog & Tiers:** `VIP` (`$100`), `Front Row` (`$50`), and `GA` (`$10`).
- **Availability View:** UI displays available tickets and tier quantities; global users book in a single display currency (`USD`).
- **Booking:** Supports booking 1+ tickets per tier and prevents two concurrent users from booking the same seat/ticket simultaneously.
- **Scope & Constraints:** Payment gateways are simulated (no external payment processor), and authentication is intentionally omitted per assignment scope.

---

## Running Locally

### Prerequisites

- Docker & Docker Compose
- Go (1.22+) and Node.js / TypeScript (if running services outside containers)

### Start with Docker Compose

```bash
docker compose up --build
```

- **API & OpenAPI Spec:** Available on the configured backend port (see the OpenAPI specification in the repository for route schemas, payloads, and responses).
- **Database:** PostgreSQL runs in a Docker container with persistent volume storage

## Concurrency, Locking & Deadlock Prevention

Under PostgreSQL's default `READ COMMITTED` isolation and MVCC, a plain `SELECT` pre-check does not acquire a row lock—two concurrent transactions can both observe a seat as `AVAILABLE` before attempting to mutate it.

1. **Tuple Locking:** Updating seat state inside an explicit transaction acquires a `RowExclusiveLock` (compatible with concurrent writes to other rows) and locks the specific target heap tuple (`page` + `offset`) until `COMMIT` or `ROLLBACK`.
2. **MVCC & `EvalPlanQual` Re-Evaluation:** When Transaction `A` holds a tuple lock and Transaction `B` attempts to update the same row, `B` waits on the lock manager. Once `A` commits, PostgreSQL re-evaluates `B`'s `WHERE` predicate (`EvalPlanQual`) against the newly committed row version. If the row is no longer eligible, `0` rows match (`RowsAffected` is short), the repository returns a conflict/unavailable error, `B` rolls back cleanly, and the API returns `409 Conflict`.
3. **Deterministic Lock Ordering:** Acquiring locks in an identical order (**Booking -> Seats**, and sorting multi-seat IDs deterministically) prevents circular wait deadlocks (`SQLSTATE 40P01`) across concurrent booking, payment, cancellation, and expiration flows.

---

## Simultaneous Seat Booking Race (`T0 -> T4`)

When two users attempt to book the exact same seat at the exact same moment, the system guarantees concurrency control and consistency using a guarded conditional `UPDATE` inside a PostgreSQL transaction (`internal/api/repo/booking.go:71`):

```sql
UPDATE event_seats
SET status = 'RESERVED', current_booking_id = :booking_id
WHERE id IN (:seat_ids) AND status = 'AVAILABLE';
```

Immediately after executing the update, the repository inspects `RowsAffected`:

```go
if res.RowsAffected != int64(len(seatIDs)) {
    return ErrSeatsUnavailable
}
```

### Step-by-Step Race Sequence

| Step   | User A (Winner)                                                                              | User B (Loser)                                                                              | PostgreSQL Lock & Row State                                                                             |
| :----- | :------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------ | :------------------------------------------------------------------------------------------------------ |
| **T0** | Sends `POST /bookings` for Seat `S1`                                                         | Sends `POST /bookings` for Seat `S1`                                                        | Seat `S1` is `AVAILABLE`                                                                                |
| **T1** | Starts transaction; executes `UPDATE ... WHERE id = 'S1' AND status = 'AVAILABLE'`           | Starts transaction; executes `UPDATE ... WHERE id = 'S1' AND status = 'AVAILABLE'`          | Postgres grants the row-level tuple lock to User A; User B blocks waiting on the lock                   |
| **T2** | Matches `S1` (`AVAILABLE`), sets `status = 'RESERVED'`, gets `RowsAffected = 1`, and commits | Waiting on row lock                                                                         | Lock releases on User A's commit; `S1` is committed as `RESERVED`                                       |
| **T3** | Receives `201 Created` with a 6-minute hold countdown                                        | Unblocks and re-evaluates `WHERE` (`EvalPlanQual`) against the newly committed row          | Row is now `RESERVED`, so `status = 'AVAILABLE'` matches `0` rows (`RowsAffected = 0`)                  |
| **T4** | —                                                                                            | Sees `RowsAffected (0) != 1`, returns `ErrSeatsUnavailable`, and rolls back the transaction | Full transaction rollback discards any uncommitted booking or snapshot rows; API returns `409 Conflict` |

### Consistency & Safety Guarantees

- **Zero Double-Booking:** A seat cannot be reserved concurrently because the `UPDATE` predicate strictly requires `status = 'AVAILABLE'` and serializes contenders on the locked row.
- **All-or-Nothing Atomicity:** If a request asks for multiple seats and any seat was already claimed, `RowsAffected != len(seatIDs)` rolls back the entire transaction so partial reservations never persist.
- **No Holds:** Rolling back a losing transaction completely discards any uncommitted booking records or seat snapshots before returning `409 Conflict`.

---

## Idempotency & Safe Retries

Clients and mobile/web networks retry requests on timeouts or transient network failures. Without idempotency, retrying `POST /bookings` or `POST /bookings/:id/pay` can double-reserve seats or duplicate payment actions.

- **Idempotency Keys (`Idempotency-Key` header):** Clients send a unique key (such as a UUIDv4) per logical mutation request.
- **Idempotent State Handling:** Persist `(idempotency_key, request_hash, status, response_code, response_body, expires_at)` with a `UNIQUE` constraint:
  - **First request:** Claims the key, executes the operation, and saves the resulting response code and payload.
  - **Duplicate retry while in-flight:** Returns `409 Conflict` (or brief retry guidance) rather than running a second mutation.
  - **Duplicate retry after completion:** Replays the stored status code and response body without mutating seats or booking state again.
  - **Key reuse with a different payload:** Rejects with `422 Unprocessable Entity` / `409 Conflict` to surface client payload mismatches.

---

## Scaling to 1M DAU & 50k Concurrent Users

I relied on optimistic locking mechanism leveraging postgreSQL row-level locking and atomic transactions.

While it guarantees correctness, a single primary database serving 1M DAU and 50k concurrent peak users—especially during high-demand ticket drops—requires read offloading, connection pooling, traffic shaping, and asynchronous background processing.

## My design decisons would be like this:

### Database Strategy (Primary, Replicas, Pooling & Partitioning)

- **Primary + Read Replicas:** Direct writes (`POST /bookings`, seat updates, payment completion, cancellation, expiration) to the **Primary** database, and serve high-volume reads (event catalogs, availability views, booking lookups) from **Read Replicas**.
- **Connection Pooling (PgBouncer):**Right now, I have simply configured connection pooling numbers based on past project experience. But for scale, I will place **PgBouncer** (in transaction pooling mode) between stateless API instances and PostgreSQL, and bound per-instance `sql.DB` `MaxOpenConns` so thousands of concurrent goroutines do not exhaust PostgreSQL backend connections or amplify lock queues.
- **Partitioning & Indexing:** Partition large historical tables (such as audit logs or completed bookings/events by time or `event_id`) and maintain composite indexes on hot lookup and filter columns to keep active working sets in memory.
- **Transactional Outbox for Fault tolerance:** Record domain events (confirmation notifications, analytics, audit logs) in an `outbox_events` table within the same database transaction as the state transition, then publish asynchronously so downstream latency never blocks booking commits.

### Redis, Expiry Events & Worker Pools

- **Caching:** Cache public event metadata and read-heavy availability views in **Redis** with short TTLs (e.g., 1–5s) or event-driven invalidation, while treating PostgreSQL as the authoritative source of truth for seat ownership transitions.
- **Redis Expiry + Queue + Worker Pool Pattern for ticket selection/reserve:**
  - Rather than relying solely on polling or postgres tuple-lock, I will store reserved tickets as a short time ttl in redis** with a **durable queue** (e.g., Redis Streams / SQS or a golang channel) and a **Go worker pool that picks the ttl expired seat reservation and toggles to AVAILABLE \*\*:
    1. A sweeper/scheduler or expiry listener enqueues `hold_expired` events (`booking_id`) onto the queue.
    2. A bounded **worker pool** of `N` Go goroutines consumes jobs with controlled concurrency, acquires locks in the exact **Booking -> Seats** order in PostgreSQL, and idempotently releases seats only when the booking is still `PENDING_PAYMENT` and past its expiration timestamp.
  - **Other Worker Pool Use Cases in Go:** Bounded background tasks such as batch notifications, webhook/audit dispatch, cache warmups, or concurrency test harnesses—always bounded with `context.Context` cancellation and graceful shutdown so goroutines never leak during traffic spikes.

### Rate Limiting & API Pagination

- **Rate Limiting:** Since the task scope was very small, I didn't add any rate limitter. But for scale of 1 Million dae and 50k concurrent users, I will apply layered rate limits at the edge/API gateway (IP/token-bucket limits) and per-client/key limits on write endpoints (`POST /bookings`, seat modifications, payment attempts) to prevent resource exhaustion, mitigate bots, retry storms, and AI bot crawlers. For extreme on-sale spikes, pair rate limiting with a **virtual waiting room / admission queue** so traffic matches downstream capacity.
- **Pagination for List APIs:** I will implement every list apis with **cursor-based (keyset) pagination** (`?cursor=...&limit=20` ordered by deterministic indexed columns such as `(created_at, id)`) for high-volume list endpoints instead of deep `OFFSET` queries that scan and discard rows linearly.

### Achieving 99.99% Availability & `<500ms` Booking p95

- **99.99% Availability (~52.6 minutes max downtime per year):**
  - I will design my application to run stateless Go API instances across **multiple Availability Zones (Multi-AZ)** behind a load balancer with active health and readiness probes (`/healthz`, `/readyz`) and zero-downtime rolling deployments.
  - I will use **Multi-AZ PostgreSQL** (synchronous standby for automatic failover) and **Multi-AZ Redis**. Actually, we can talk and discuss the design of database more thoroughly based on application nature. There is no such fixed design architecture for this.
- **Booking Request `p95 < 500ms`:**
  - I will keep database transactions short and lock-minimal (no external calls or slow loops while holding row locks).
  - I will rely on indexed lookups, bounded DB pools, experiment with the pool numbers in real traffic to find the efficient number for maxOpen, maxIdle, timeouts. I will design fast idempotency checks, and lean JSON payloads to process them in mininum number of times.
  - Monitor endpoint p50/p95/p99 latency, DB query duration, lock wait time, and connection pool wait time to detect bottlenecks early. I will tools to collect logs and visualize and find bottlenecks to perform optimization.

### Monolith vs. Microservices (When to Split)

- **I Start with a Well-Structured Modular Monolith:** Clear internal domain boundaries (`events`, `seats`, `bookings`, `payments`, `expiry`) inside a single Go codebase keep network hops low, simplify local development (`docker compose up`), and preserve straightforward ACID transactions without distributed two-phase commit complexity.
- **I will only Split Into Services Only When Needed:** Extract separate services only when a domain has **distinct scaling profiles, independent release cadences, separate data stores, or team ownership boundaries** (for example, isolating heavy async notification/analytics workers or a dedicated payment/ledger service once traffic and team size warrant it).

### AWS Deployment, CI/CD & Observability Strategy

- **AWS Topology:**
  - **Frontend & Edge:** React + TypeScript static assets hosted on **S3** and delivered via **CloudFront** (with WAF and edge rate limiting).
  - **Compute:** Containerized Go APIs and worker processes running on **ECS Fargate** (or **EKS**) across multiple AZs behind an **Application Load Balancer (ALB)**, with **SQS** (and **SNS** for fan-out) handling asynchronous jobs.
  - **Data:** **RDS for PostgreSQL (Multi-AZ + Read Replicas)** and **ElastiCache for Redis (Multi-AZ)**.
- **Infrastructure as Code & CI/CD:** Provision VPC networking, subnets, security groups, ECS/RDS/Redis/SQS resources, and IAM roles via **Terraform** with versioned environment configurations. Use **GitHub Actions** to run linting, unit and race tests (`go test -race`), frontend builds, container builds/pushes to **ECR**, and automated rolling or canary deployments.
- **Observability:** Emit structured JSON logs with request correlation IDs (`X-Request-ID`), export metrics (RPS, error rates, p50/p95/p99 latency, DB/Redis pool utilization, queue depth) to **Prometheus / Grafana / CloudWatch**, trace requests end-to-end for visualization and optimization insights
