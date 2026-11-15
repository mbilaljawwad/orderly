# Orderly plan

This plan covers what Orderly does and the rules it must follow. It also lists what is out of scope and the order it gets built in. The README explains how to run it; this file explains what to build and why.

## 1. Problem

A small online shop needs a backend to sell products. Customers browse, add items to an order and pay. The shop must never sell stock it doesn't have, never charge a customer twice, and always tell the customer what happened to their order.

## 2. Users and roles

| Role | Can do |
|---|---|
| **Guest** | Browse products, register, log in |
| **Customer** | Everything a guest can, plus place orders, see their own orders and cancel a pending order |
| **Admin** | Manage products and stock, see all orders, refund an order |
| **System** | Internal services acting on events (inventory, payment, notifications) |

## 3. Use cases

### Must have

1. **Browse products:** list products with cursor pagination and view one product.
2. **Register and log in:** email + password; get an access token and a refresh token.
3. **Place an order:** a customer submits product IDs and quantities and gets back an order in `pending` state.
4. **Reserve stock:** stock for every line is reserved, or none of it is.
5. **Take payment:** the mock payment provider charges the order total.
6. **Confirm or cancel:** the order becomes `confirmed` on payment success. On failure it becomes `cancelled` and the reserved stock is released.
7. **Notify:** the customer gets a confirmation or cancellation message (stubbed email/SMS).
8. **View my orders:** a customer lists and opens only their own orders.
9. **Manage catalogue:** an admin creates and updates products and sets stock levels.

### Should have

10. **Cancel a pending order:** a customer can cancel before payment completes.
11. **Admin order list:** filter by status and date.
12. **Refund:** an admin refunds a confirmed order, and stock is returned.

### Won't have (for now)

- Real payment providers, real email or SMS
- Shopping cart persistence across devices
- Discounts, coupons, taxes, shipping rates
- Multiple currencies (everything is PKR, stored in minor units)
- Product search beyond simple filters
- A frontend (curl, Postman or a tiny test client only)

## 4. Domain model

```mermaid
erDiagram
    USER ||--o{ ORDER : places
    ORDER ||--|{ ORDER_LINE : contains
    PRODUCT ||--o{ ORDER_LINE : "appears in"
    PRODUCT ||--|| STOCK : has
    ORDER ||--o| PAYMENT : "paid by"
    ORDER ||--o{ STOCK_RESERVATION : holds

    USER {
        uuid id
        string email
        string password_hash
        string role
    }
    PRODUCT {
        uuid id
        string name
        int price_minor
        bool active
    }
    STOCK {
        uuid product_id
        int on_hand
        int reserved
        int version
    }
    ORDER {
        uuid id
        uuid user_id
        string status
        int total_minor
        timestamptz created_at
    }
    ORDER_LINE {
        uuid order_id
        uuid product_id
        int quantity
        int unit_price_minor
    }
    STOCK_RESERVATION {
        uuid order_id
        uuid product_id
        int quantity
        timestamptz expires_at
    }
    PAYMENT {
        uuid id
        uuid order_id
        string status
        int amount_minor
        string provider_ref
    }
```

### Order lifecycle

```mermaid
stateDiagram-v2
    [*] --> pending: order placed
    pending --> reserved: stock reserved
    pending --> cancelled: out of stock / customer cancels
    reserved --> confirmed: payment succeeded
    reserved --> cancelled: payment failed (stock released)
    confirmed --> refunded: admin refunds (stock returned)
    cancelled --> [*]
    refunded --> [*]
```

## 5. Business rules

| # | Rule |
|---|---|
| R1 | Money is stored as integers in minor units (paisa). No floats anywhere. |
| R2 | Each order line has quantity 1 to 10. An order has 1 to 20 lines. |
| R3 | The unit price is copied onto the order line when the order is placed, so later price changes don't affect it. |
| R4 | `available = on_hand - reserved` can never go below zero, even under concurrent orders. |
| R5 | Stock is reserved for all lines or none (all-or-nothing). |
| R6 | A reservation expires after 15 minutes if payment hasn't finished, and the stock is released. |
| R7 | `POST /orders` requires an `Idempotency-Key`. The same key from the same user returns the original result for 24 hours. |
| R8 | A customer can only read their own orders. Someone else's order returns 404, not 403. |
| R9 | Only admins can change products, stock or refund orders. |
| R10 | Every state change publishes an event, and no event is lost if a service crashes (transactional outbox). |
| R11 | Consumers are idempotent: processing the same event twice has the same effect as once. |
| R12 | Inactive products can't be ordered but still show on past orders. |

## 6. Events

| Event | Published by | Consumed by | Payload (main fields) |
|---|---|---|---|
| `order.placed` | order-service | inventory, order-view | order_id, user_id, lines, total |
| `inventory.reserved` | inventory-service | payment, order-service, order-view | order_id, expires_at |
| `inventory.failed` | inventory-service | order-service, order-view | order_id, reason |
| `inventory.released` | inventory-service | order-view | order_id |
| `payment.succeeded` | payment-service | order-service, order-view, notifications | order_id, payment_id, amount |
| `payment.failed` | payment-service | order-service, inventory, order-view | order_id, reason |
| `order.confirmed` | order-service | order-view, notifications | order_id |
| `order.cancelled` | order-service | order-view, notifications | order_id, reason |

Events are keyed by `order_id` so all events for one order stay in order on one Kafka partition. Every event carries `event_id`, `type`, `version`, `occurred_at`.

## 7. Non-functional requirements

| Area | Target |
|---|---|
| Latency | p95 under 200 ms for reads, under 400 ms for `POST /orders` (before async steps) |
| Throughput | 200 orders/s and 2,000 product reads/s on a laptop-sized setup |
| Correctness | 0 oversold items and 0 double charges in the concurrency and retry tests |
| Availability | One service going down must not take down product browsing |
| Security | Passwords hashed with argon2id; access tokens live 15 min; secrets only in env vars |
| Observability | Every request has a request ID in logs; RED metrics per endpoint; traces across services |
| Testability | Domain logic tested without a database; integration tests use real Postgres via testcontainers |

## 8. Architecture decisions

| Decision | Choice | Why | Revisit when |
|---|---|---|---|
| Start as | One service (modular monolith) | Simple to build and test first | Week 6, when inventory is split out |
| DB access | pgx + sqlc | Plain SQL, type-safe, no hidden queries | Queries become highly dynamic |
| Stock concurrency | Row lock (`FOR UPDATE`) on stock | Stock rows are hot; correctness first | Contention shows up in load tests |
| Internal calls | gRPC | Typed contracts, deadlines | Never for public API |
| Events | Kafka + outbox | Replay, many consumers, no lost events | — |
| Background jobs | RabbitMQ | Per-message ack, easy DLQ | — |
| Saga style | Choreography | Only 3 steps with clear owners | Flow grows past 4–5 steps |
| Hosting | Railway first, Kubernetes for learning | Fast deploys for a solo dev | Many services or custom networking |

Record the full reasoning for each in `docs/design.md` as you build.

## 9. Milestones

| Week | Dates | Milestone | Done when |
|---|---|---|---|
| 0 | 24–25 Oct | Repo and tooling | `make test` and `make lint` pass |
| 1 | 26 Oct–1 Nov | Domain model | R2, R4 and R5 proven by unit tests without a DB |
| 2 | 2–8 Nov | REST API | Orders created and listed with curl; graceful shutdown works |
| 3 | 9–15 Nov | PostgreSQL | 50 concurrent orders for 10 items → exactly 10 succeed |
| 4 | 16–22 Nov | Redis + auth | Cache hits logged; 429 on rate limit; R7, R8, R9 tested |
| 5 | 23–29 Nov | Docker + Railway | Push to main deploys; `/healthz` live on Railway |
| 6 | 30 Nov–6 Dec | gRPC split | Inventory down → order creation fails fast with a clear error |
| 7 | 7–13 Dec | Kafka + RabbitMQ | Kafka restart loses no events (R10, R11); bad message goes to DLQ |
| 8 | 14–20 Dec | Saga + CQRS | Failed payment releases stock and cancels the order |
| 9 | 21–27 Dec | Kubernetes | Rolling update with zero failed requests |
| 10 | 28–31 Dec | Load test + design doc | NFR targets measured with k6; `docs/design.md` complete |

## 10. Risks

| Risk | Mitigation |
|---|---|
| A week slips | Cut stretch items, never the checkpoint |
| Over-relying on AI for code | Write the core first, then ask AI to review |
| Kafka/K8s setup eats the week | Use Docker Compose and kind with known-good configs; time-box setup to 2 hours |
| Railway costs | Use the free/hobby tier; stop services when not in use |

## 11. Open questions

- Is PKR the only currency, or should the money type carry a currency code from day one?
- Should cancelled orders be deleted after some time, or kept forever?
- Does a refund need partial amounts, or only full refunds?
