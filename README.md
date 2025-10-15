# Subscription Service

A microservice for managing user subscriptions.  
Built with **Go**, uses **PostgreSQL** for persistent storage, and is fully covered by **unit tests** for all CRUD operations and additional handlers.

---

## Features

- Create a subscription — `POST /subscription`
- Retrieve a subscription by ID — `GET /subscription/{id}`
- Update a subscription — `PUT /subscription/{id}`
- Delete a subscription — `DELETE /subscription/{id}`
- List subscriptions with filtering and pagination — `GET /subscription/list`
- Calculate total subscription cost within a period — `GET /subscription/cost`
- Swagger documentation available at `/swagger/`

---

## Architecture

The project is organized into modules:

```
subscription/
├── cmd/
│   └── server/            # Application entry point
├── pkg/
│   ├── api/               # HTTP handlers, routing, middleware
│   └── storage/
│       ├── postgres/      # PostgreSQL repository implementation
│       └── models.go      # Data models and interfaces
├── migrations/            # SQL migrations for database schema
├── docker-compose.yml     # Docker environment configuration
├── Dockerfile             # Multi-stage Docker build
└── go.mod / go.sum        # Go module dependencies
```

---

## Run with Docker

```bash
docker compose up --build
```

By default, the following containers are launched:

- **subscription-app** — Go application (port `8080`)
- **subscription-db** — main PostgreSQL database (port `5432`)
- **subscription-test-db** — test PostgreSQL database (port `5433`)

---

## API Examples

### Create a subscription
**POST** `/subscription`

```json
{
  "service_name": "Netflix",
  "price": 990,
  "user_id": "f3c2d882-1b60-4e53-90ad-45a03a0d8b33",
  "start_date": "2025-10-15T10:00:00Z",
  "end_date": "2025-12-15T10:00:00Z"
}
```

### Get a subscription
**GET** `/subscription/{id}`

**Response:**
```json
{
  "id": 1,
  "service_name": "Netflix",
  "price": 990,
  "user_id": "f3c2d882-1b60-4e53-90ad-45a03a0d8b33",
  "start_date": "2025-10-15T10:00:00Z",
  "end_date": "2025-12-15T10:00:00Z",
  "created_at": "2025-10-15T10:05:00Z",
  "updated_at": "2025-10-15T10:05:00Z"
}
```

### List subscriptions
**GET** `/subscription/list?user_id=<uuid>&limit=10&offset=0`

**Response:**
```json
[
  { "id": 1, "service_name": "Netflix", "price": 990, ... },
  { "id": 2, "service_name": "Okko", "price": 1290, ... }
]
```

### Calculate total subscription cost
**GET** `/subscription/cost?from=2025-10-01&to=2025-10-31&user_id=<uuid>`

**Response:**
```json
{
  "from": "2025-10-01",
  "to": "2025-10-31",
  "user_id": "f3c2d882-1b60-4e53-90ad-45a03a0d8b33",
  "total_cost": 2280
}
```

---

## Database Migrations

```sql
CREATE TABLE IF NOT EXISTS subscriptions (
    id BIGSERIAL PRIMARY KEY,
    service_name TEXT NOT NULL,
    price INTEGER NOT NULL CHECK (price >= 0),
    user_id UUID NOT NULL,
    start_date TIMESTAMP NOT NULL,
    end_date TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_subscription ON subscriptions (user_id, service_name);
CREATE INDEX IF NOT EXISTS idx_subscriptions_start ON subscriptions(start_date);
```

---

## Swagger

After starting the service, documentation is available at:  
- [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
