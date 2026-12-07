# OLX API

A Go backend for a classifieds marketplace inspired by OLX. It provides HTTP endpoints for managing listings, backed by PostgreSQL.

## Features

- Create, list and delete marketplace listings.
- Retrieve up to 100 recent listings, newest first.
- JSON request and response handling.
- Parameterized SQL queries, request IDs and structured logging.
- Database migrations and environment-based configuration.
- HTTP server timeouts and a health endpoint.

## Tech stack

| Component | Technology |
| --- | --- |
| Language | Go 1.26.5 |
| HTTP server | Standard library `net/http` |
| Database | PostgreSQL |
| Driver | pgx v5 / `database/sql` |
| Migrations | golang-migrate v4 |
| Configuration | godotenv |
| Logging | `log/slog` |

## Getting started

### 1. Prerequisites

Install Go 1.26.5 or a compatible newer version, PostgreSQL, Git and Make (optional).

### 2. Clone the repository

```bash
git clone https://github.com/V15HNUPM/olx-api.git
cd olx-api
go mod download
```

### 3. Set up PostgreSQL

Start PostgreSQL. On Linux, with a typical local PostgreSQL installation, open the administrative shell:

```bash
sudo -u postgres psql
```

Create a dedicated local development user and database:

```sql
CREATE ROLE olx_user WITH LOGIN PASSWORD 'local_dev_password';
CREATE DATABASE olx_db OWNER olx_user;
\q
```

### 4. Configure environment variables

Create a `.env` file in the repository root:

```dotenv
PORT=8080
ENV=development
DATABASE_URL=postgres://olx_user:local_dev_password@localhost:5432/olx_db?sslmode=disable
```

| Variable | Description |
| --- | --- |
| `PORT` | HTTP listening port, without a leading colon |
| `ENV` | Environment name; required even for migrations |
| `DATABASE_URL` | PostgreSQL connection URL |

All three variables are required. The values above are local development examples, not built-in defaults. Replace the credentials with your own. Use TLS for remote database connections and never commit secrets. The `.env` file is already ignored by Git.

### 5. Apply database migrations

```bash
make migrate-up
```

Without Make:

```bash
go run ./cmd/migrate up
```

Run these commands from the repository root. The migration runner reads SQL migrations from `migrations/`. A `no change` message can mean the database is already up to date.

### 6. Start the server

```bash
make run
```

Or run directly:

```bash
go run ./cmd/api
```

With the example configuration, the API listens at `http://localhost:8080`.

### 7. Check the server

```bash
curl -i http://localhost:8080/healthz
```

## API reference

| Method | Endpoint | Description | Success status |
| --- | --- | --- | --- |
| GET | `/healthz` | Health endpoint | Check response |
| GET | `/listings` | List recent listings | 200 |
| POST | `/listings` | Create a listing | 201 (intended) |
| DELETE | `/listings/{id}` | Delete a listing by ID | 204 |

### List listings

```bash
curl http://localhost:8080/listings
```

Example response (illustrative):

```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Used bicycle",
    "description": "Good condition",
    "price": 4500,
    "city": "Kollam",
    "created_at": "2026-12-01T10:00:00Z"
  }
]
```

An empty result is returned as `[]`. The endpoint currently has a fixed limit of 100 and no pagination parameters.

### Create a listing

```bash
curl -i -X POST http://localhost:8080/listings \
  -H 'Content-Type: application/json' \
  -d '{"title":"Used bicycle","description":"Good condition","price":4500,"city":"Kollam"}'
```

The handler requires a nonblank title and rejects malformed JSON with HTTP 400. Price is represented as an integer in the listing model.

> **Current implementation issue:** the INSERT returns two columns (`id`, `created_at`), but the handler scans three destinations. Until corrected, creation can return HTTP 500 even when the insert succeeds. Check the listing collection before retrying.

### Delete a listing

Replace the example ID with an actual listing ID:

```bash
curl -i -X DELETE http://localhost:8080/listings/550e8400-e29b-41d4-a716-446655440000
```

The handler returns HTTP 204 with no response body when the SQL operation succeeds. It does not currently distinguish a missing listing from a deleted one.

## Project structure

```text
olx-api/
├── cmd/
│   ├── api/          # HTTP server entry point
│   └── migrate/      # Migration command
├── internal/
│   ├── config/       # Environment configuration
│   ├── db/           # Database connection
│   ├── handlers/     # HTTP handlers
│   ├── httpx/        # HTTP error helpers
│   └── middleware/   # Request middleware
├── migrations/       # Database migrations
├── seeds/            # Seed files
├── .gitignore
├── Makefile
├── go.mod
└── go.sum
```

## Development commands

| Command | Purpose |
| --- | --- |
| `make build` | Build the server to `bin/api` |
| `make run` | Build and start the server |
| `make migrate-up` | Apply pending migrations |
| `make migrate-down` | Roll back one migration |
| `go test ./...` | Run available Go tests |
| `go vet ./...` | Run static checks |

Migration rollback can remove data. Use it carefully.

## Troubleshooting

- **Required environment variable missing:** check `.env` and run from the repository root.
- **Database connection refused:** ensure PostgreSQL is running and the host and port are correct.
- **Authentication failed:** verify the database username and password.
- **Relation does not exist:** apply the migrations to the same database used by the API.
- **Port already in use:** choose another `PORT` and update your request URLs.

## Current limitations and future improvements

This is a development-stage backend, not an official OLX service. The registered listing routes do not currently have authentication or authorization. Do not expose the service publicly as-is.

Potential improvements include fixing the creation handler, adding authentication and listing ownership, update and single-listing endpoints, pagination and filtering, consistent error responses, stronger validation and integration tests.
