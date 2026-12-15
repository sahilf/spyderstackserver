# SpyderStack Server

The backend API for **SpyderStack**, a job search engine built on a distributed Go crawler that collects 100,000+ job listings a day from 250+ company career pages. The crawler writes listings to MongoDB; this service lets users sign in and search them, and a Flutter web app is the front end.

## What it does

- **Job search** (`GET /jobs-search`): filter by title, company, location, experience level, and date posted, with pagination, newest first.
- **Counts and facets** (`GET /jobs-count`, `GET /search-facets`): total counts grouped by facet values, plus prefix autocomplete for companies and locations.
- **Sign-in with Google** (`GET /auth/google/callback`): OAuth 2.0 login, then JWT access and refresh tokens issued as cookies.
- **Sessions** (`GET /session-status`, `GET /logout`): refresh tokens are tracked in Redis so a logout revokes them server-side.

## How it's built

| Area | Choice |
|---|---|
| Language and HTTP | Go 1.24, [Echo](https://echo.labstack.com/) |
| API contract | OpenAPI spec in `api/swagger.yml`; request/response types and route wiring generated with `oapi-codegen` |
| Data | MongoDB (`jobs`, `company_metadata`, `users` collections) |
| Sessions | Redis, with `redsync` distributed locks |
| Auth | Google OAuth 2.0 (`golang.org/x/oauth2`), JWT (`golang-jwt`) |
| Logging | `zap` with rotating log files via `lumberjack` |
| Tests | Unit tests for handlers, integration tests for MongoDB, Redis, and logging |

```
cmd/server/          entry point: loads config, connects MongoDB and Redis, starts Echo on :8080
api/swagger.yml      OpenAPI contract (source of truth for the generated code)
internal/api/        generated types and Echo server interface
internal/handler/    auth, jobs, and facet handlers
internal/session_manager/, internal/jwt_util/, internal/oauth/   session and token logic
pkg/mongodb/, pkg/redis/, pkg/log/   clients and logger
```

## Running it

Secrets come from environment variables referenced in `config/spyderstack_server_config.json` and are never committed:

```bash
export CONFIG_PATH=config/spyderstack_server_config.json
export MONGODB_USERNAME=... MONGODB_PASSWORD=...
export REDIS_PASSWORD=...
export ACCESS_TOKEN_SECRET=... REFRESH_TOKEN_SECRET=...
export GOOGLE_CLIENT_ID=... GOOGLE_CLIENT_SECRET=...

make generate        # regenerate API types from swagger.yml (needs oapi-codegen)
go run ./cmd/server  # serves on http://localhost:8080
go test ./...        # integration tests expect local MongoDB and Redis
```
