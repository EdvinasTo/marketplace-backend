# Marketplace backend

Go REST API for the marketplace frontend. It provides authentication, product/catalog and promotion endpoints, a local cart checkout flow with simulated payment attempts, and authenticated order history/details.

## Requirements

- Go version declared by `go.mod` (`1.26.10`)
- Docker with Docker Compose, or a reachable PostgreSQL database
- The `golang-migrate` CLI for applying the SQL migrations

## Configure the environment

Copy `.env.example` to `.env`, then fill in the values. The API and seed command load `.env` automatically when it is present in the backend directory.

```sh
cp .env.example .env
```

In Windows PowerShell, use `Copy-Item .env.example .env`.

| Variable | Required | Description | Local value / how to get it |
| --- | --- | --- | --- |
| `APP_PORT` | Yes | TCP port for the API server. | `8080` is the documented local default. |
| `DATABASE_URL` | Yes | PostgreSQL connection URL. | Start the included database with Compose and use `postgres://marketplace:local_dev_password@localhost:5432/marketplace?sslmode=disable`. For a hosted database, copy its PostgreSQL connection URL from the provider and follow its SSL requirements. |
| `FRONTEND_URL` | Yes | Exact frontend origin allowed by CORS. | `http://localhost:5173` for Vite's normal local port; for production, use the deployed frontend origin without a path. |
| `JWT_SECRET` | Yes | HMAC secret used to sign access tokens. Must be at least 32 bytes. | Generate a private random value, for example `openssl rand -base64 48`. Keep it out of source control and use the same value across API instances. |

The current seed command does not create user accounts. Register through the API or frontend after starting the service.

## Start PostgreSQL

From this directory:

```sh
docker compose up -d postgres
```

The Compose file creates a local database named `marketplace` and exposes PostgreSQL on port `5432`. Its local development credentials match the connection URL above. To stop the database while retaining its data, run `docker compose stop postgres`.

## Apply database migrations

Migrations are versioned SQL files in `migrations/`. They are not applied automatically when the API starts. Install the `golang-migrate` CLI with PostgreSQL support, for example:

```sh
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

The CLI does not load `.env` by itself. In Bash, set the connection URL and apply all up migrations:

```sh
export DATABASE_URL='postgres://marketplace:local_dev_password@localhost:5432/marketplace?sslmode=disable'
migrate -path migrations -database "$DATABASE_URL" up
```

In Windows PowerShell:

```powershell
$env:DATABASE_URL = 'postgres://marketplace:local_dev_password@localhost:5432/marketplace?sslmode=disable'
migrate -path migrations -database $env:DATABASE_URL up
```

The migrations create the schema and install the `pg_trgm` extension/index used for fuzzy product-name search. To roll back the latest migration, use `migrate -path migrations -database "$DATABASE_URL" down 1` (or `$env:DATABASE_URL` in PowerShell). Review the down migration before applying it because it reverses schema changes.

## Seed development data

After the migrations are applied, run from this directory:

```sh
go run ./cmd/seed
```

The command seeds promotions, categories, regions, platforms, products and digital keys, in dependency order. Seeds are designed to be repeatable for local development. Product seeding includes each supported product type; the digital-key seed provides at least five demo keys per product. These are sample data, not production keys.

## Run the API

With PostgreSQL configured and migrations applied:

```sh
go run ./cmd/api
```

The server listens on `APP_PORT`. The API prefix is `/api/v1`; with the local settings the base URL is `http://localhost:8080/api/v1`.

## Architecture

- `cmd/api/` wires repositories, services, handlers, middleware and routes.
- `cmd/seed/` runs the repeatable development-data seeders.
- `internal/` contains the application. Feature packages generally separate entities, repositories, services, handlers and DTOs. `auth` owns registration/login/JWT validation; product/catalog and promotions own reads; `checkout` coordinates entity repositories in a transaction; order/payment/order-item/digital-key packages own commerce persistence.
- `internal/shared/dto/` contains shared response DTOs.
- `seeds/` contains seed definitions and database insertion logic.
- `migrations/` contains paired, numbered `.up.sql` and `.down.sql` schema changes.

## Technologies

Go, Gin, GORM, PostgreSQL, `golang-jwt/jwt/v5`, `google/uuid`, `shopspring/decimal`, and bcrypt from `golang.org/x/crypto`.

## Main endpoints

- `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, and authenticated `GET /api/v1/auth/me`
- `GET /api/v1/products`, `GET /api/v1/products/:id`, and `GET /api/v1/products/cart`
- `GET /api/v1/categories`, `GET /api/v1/platforms`, and `GET /api/v1/regions`
- `GET /api/v1/promotions` and `GET /api/v1/promotions/:id`
- Authenticated `POST /api/v1/checkout`, `GET /api/v1/orders`, and `GET /api/v1/orders/:id`

For deployment, set the environment variables from the deployment's database provider, API host, frontend origin, and a securely generated JWT secret. Use a managed PostgreSQL URL or a production database; do not reuse the Compose development password.
