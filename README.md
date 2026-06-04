# Gin MySQL API Boilerplate

Production-oriented REST API boilerplate using Go, Gin, MySQL, GORM, SQL migrations, Viper config, and Zap logging.

## Stack

- Go
- Gin
- MySQL 8+
- GORM with `gorm.io/driver/mysql`
- `golang-migrate` SQL migrations
- Viper environment configuration
- Zap structured logging
- Gin binding and `go-playground/validator`
- bcrypt password hashing
- JWT login token
- Docker and Docker Compose

## Requirements

- Go 1.25+ locally
- Docker and Docker Compose
- MySQL 8+ if not using Docker
- `migrate` CLI for database migrations

Install migration CLI:

```bash
go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Optional development tools:

```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install mvdan.cc/gofumpt@latest
```

## Project Structure

```txt
cmd/api              API entrypoint
cmd/seed             database seed runner
config               environment config loader
db/migrations        SQL migration files
db/seeds             idempotent seed SQL
internal/app         Gin application wiring
internal/bootstrap   database, logger, validator setup
internal/domain      domain modules
internal/middleware  HTTP middleware
internal/response    API response helpers
internal/route       route registration
pkg                  reusable helpers
scripts              build and migration scripts
```

## Quick Start

Create local env file:

```bash
cp .env.example .env
```

Start MySQL:

```bash
docker compose up -d mysql
```

Run migrations:

```bash
make migrate-up
```

Run seed:

```bash
make seed
```

Start API:

```bash
make run
```

The API runs on:

```txt
http://localhost:8080
```

## Environment

Main environment variables are defined in `.env.example`.

Important values:

```env
APP_ENV=development
APP_PORT=8080

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=root
DB_NAME=app_db

JWT_SECRET=change-this-secret
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

Do not commit `.env`.

## API Endpoints

Health:

```txt
GET /healthz
GET /readyz
```

Auth:

```txt
POST /api/v1/auth/register
POST /api/v1/auth/login
```

Users:

```txt
POST   /api/v1/users
GET    /api/v1/users
GET    /api/v1/users/:id
PUT    /api/v1/users/:id
DELETE /api/v1/users/:id
```

Example register request:

```json
{
  "name": "Admin",
  "email": "admin@example.com",
  "password": "password123"
}
```

Example login request:

```json
{
  "email": "admin@example.com",
  "password": "password123"
}
```

User list supports pagination:

```txt
GET /api/v1/users?page=1&limit=20&search=admin&sort=created_at&order=desc
```

Allowed sort fields:

```txt
id, name, email, status, created_at, updated_at
```

## Response Format

Success:

```json
{
  "success": true,
  "message": "users retrieved",
  "data": [],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 0,
    "total_pages": 0
  }
}
```

Error:

```json
{
  "success": false,
  "message": "validation failed",
  "errors": [],
  "request_id": "generated-request-id"
}
```

## Migrations

Create migration:

```bash
make migrate-create name=create_products_table
```

Apply migrations:

```bash
make migrate-up
```

Rollback one migration:

```bash
make migrate-down
```

Force migration version:

```bash
make migrate-force version=1
```

Rules:

- Use SQL files under `db/migrations`.
- Do not use GORM `AutoMigrate` for production schema changes.
- Every migration must include `.up.sql` and `.down.sql`.
- Do not edit migrations that already ran in shared, staging, or production environments.

## Seed

Seed SQL is stored in:

```txt
db/seeds/seed.sql
```

Run seed:

```bash
make seed
```

The seed is idempotent and uses `ON DUPLICATE KEY UPDATE`.

## Development Commands

```bash
make run
make test
make lint
make fmt
make tidy
make seed
make build-linux
make build-windows
make build-all
```

PowerShell build:

```powershell
./scripts/build.ps1
```

## Testing

Run tests:

```bash
go test ./...
```

Run race and coverage checks when cgo and a C compiler are available:

```bash
go test -race -cover ./...
```

## Build

Build API for current platform:

```bash
go build ./cmd/api
```

Build Linux and Windows binaries:

```bash
make build-all
```

On Windows PowerShell:

```powershell
./scripts/build.ps1
```

## Docker

Build image:

```bash
make docker-build
```

Run MySQL locally:

```bash
docker compose up -d mysql
```

Stop services:

```bash
docker compose down
```

## Production Notes

- Set `APP_ENV=production`.
- Use a strong `JWT_SECRET` from environment or secret manager.
- Keep `.env` out of git.
- Use least-privilege MySQL credentials.
- Configure explicit CORS origins.
- Run SQL migrations before deploying the new binary or container.
- Do not expose raw database errors to API clients.
- Run the Docker image as non-root.
- Put HTTPS termination behind a reverse proxy or load balancer.

## Verification Checklist

Before merge or deployment:

```bash
gofumpt -w .
go mod tidy
golangci-lint run ./...
go test -race -cover ./...
go build ./cmd/api
```

If `gofumpt`, `golangci-lint`, cgo, or a C compiler are unavailable locally, run the full checklist in CI.

