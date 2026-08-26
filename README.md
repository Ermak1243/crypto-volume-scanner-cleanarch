# Crypto Volume Scanner (Clean Architecture)

REST API service for real-time monitoring of cryptocurrency order books across multiple exchanges. The system detects when a specific trading volume appears at a given price level and alerts the user.

## Features

- **User management** — registration, authentication (PASETO tokens), password update, account deletion
- **Volume alerts** — users subscribe to exchange + trading pair + exact volume value
- **Real-time scanning** — continuous order book polling with binary-search-based volume detection
- **Multi-exchange** — Binance and Bybit support with extensible architecture
- **In-memory storage** — found volumes stored concurrently per user, accessible via API
- **Graceful shutdown** — proper handling of SIGTERM/SIGINT with context cancellation
- **Adaptive rate limiting** — conservative fixed backoff with `Retry-After`/`418` handling and proactive used-weight monitoring per exchange
- **Swagger docs** — auto-generated OpenAPI 2.0 documentation via swaggo

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.23 |
| HTTP Framework | Fiber v2 |
| Database | PostgreSQL + sqlx |
| Auth | PASETO v4 |
| Config | cleanenv (env files) |
| Logging | Zap |
| JSON | go-json |
| Migrations | migrate |
| Swagger | swaggo/swag + go-swagger |
| Containerization | Docker + Docker Compose |

## Architecture

The project follows **Clean Architecture** principles with dependency inversion:

```text
cmd/app/            Entry point
internal/
  app/              Application bootstrap and wiring
  config/           Configuration structs (env-based)
  database/         PostgreSQL connection
  exchange/         Exchange interfaces and implementations
    binance/        Binance API client
    bybit/          Bybit API client
  repository/       Data access layer
  service/          Business logic layer
api/server/
  route/            HTTP route definitions
  controller/       Request handlers
  middleware/       Fiber middleware (CORS, auth, etc.)
pkg/logger/         Structured logging (Zap wrapper)
migrations/         SQL migration files
docs/               Swagger documentation (auto-generated)
```

### Architectural Decisions

**Dependency Inversion Principle (DIP)**
- The `exchange` package defines minimal consumer interfaces (ports) for its dependencies
- Service layer implements these interfaces
- Dependencies are injected via constructors, not created internally
- The `exchange` package does not import `service` or `orderbook` directly

**Consumer-Defined Interfaces**
- Each package defines only the methods it needs from dependencies
- Narrow interfaces reduce coupling and improve testability
- Mocks are generated using `mockery` with `inpackage: true` for private interfaces

**Graceful Shutdown**
- All background workers accept `context.Context` for cancellation
- Application waits for all workers to finish before closing database connections
- Proper handling of `SIGTERM` (Docker/Kubernetes) and `SIGINT` (Ctrl+C)

**Extensibility**
- New exchanges are added by implementing `ExchangeConfigs` interface
- No changes to core logic required when adding new exchanges
- Composite pattern aggregates multiple exchange providers

### Rate Limiting Strategy

Exchange workers stay within the exchanges' API rate limits using a
conservative fixed-backoff strategy:

- **Reactive**: on `429` the worker waits `min(Retry-After, MaxBanWait) + threshold`
  (interruptible by shutdown) and increases the polling interval by a fixed step;
  on `418` (IP ban) the interval is pinned to the ceiling immediately.
- **Proactive**: for exchanges that report used request weight
  (e.g. `X-MBX-USED-WEIGHT-1M`), the worker slows down in advance once usage
  exceeds the threshold (80% by default).
- **Recovery**: after successful requests the interval gradually returns to the
  per-exchange base interval.

#### Why rate limits are not configured via environment variables

Rate limits are **properties of the external APIs and of the backoff algorithm**,
not deployment parameters:

- `UsedWeightHeader` / `WeightLimit` differ per exchange *section* (spot vs
  futures) and are dictated by the exchange, so they live next to each
  provider's code (`internal/exchange/binance`, `internal/exchange/bybit`).
  Expressing them via global env vars would require one prefix per section
  and would risk silent misconfiguration.
- Strategy constants (`StepIncrease`, `RecoveryStep`, thresholds, caps) are
  engineering decisions that do not change between dev/prod; they are compiled
  defaults with safe values.

Environment configuration is reserved for things that genuinely vary per
deployment (ports, DSN, keys, timeouts). If operational overrides for the
backoff strategy are ever needed, they will be introduced as a small set of
global "safety valves" merged into the defaults at the composition root
(`internal/app`), keeping the `config` and `exchange` packages decoupled.

## Project Structure

```text
.
├── cmd/app/main.go              # Application entry point
├── internal/
│   ├── app/app.go               # Bootstrap, dependency injection
│   ├── config/                  # Configuration (env structs)
│   ├── database/postgres/       # DB connection
│   ├── exchange/                # Exchange interfaces and ports
│   │   ├── binance/             # Binance implementation
│   │   │   └── dto/             # Binance API DTOs
│   │   └── bybit/               # Bybit implementation
│   │       └── dto/             # Bybit API DTOs
│   ├── repository/              # Database queries
│   ├── service/                 # Business logic
│   └── orderbook/               # In-memory order book
├── api/server/
│   ├── route/                   # Route setup
│   ├── controller/              # HTTP handlers
│   └── middleware/              # HTTP middleware
├── pkg/logger/                  # Logger package
├── migrations/                  # SQL migrations
├── docs/                        # Swagger docs (generated)
├── test/                        # Integration tests
├── configs/
│   ├── .env.example             # Example environment config
│   └── tests.env.example        # Example test environment config
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── go.mod
```

## Getting Started

### Prerequisites

- Docker and Docker Compose
- Go 1.23+ (for local development)
- PostgreSQL (for local development without Docker)

### Quick Start

1. Clone the repository:
```bash
git clone https://github.com/your-username/cvs.git
cd cvs
```

2. Configure environment:
```bash
cp configs/.env.example .env
# Edit .env with your settings

# Optional: only needed if you plan to run integration tests
cp configs/tests.env.example tests.env
```

3. Start all services:
```bash
make up
```

4. Apply database migrations:
```bash
make migrate-up
```

5. Verify everything is running:
```bash
make status
make health
```

The API is now available at `http://localhost:8000`.

**Note:** Integration tests (`make test-integration`) require `tests.env`. If you only run unit tests (`make test-unit`), this file is not needed.

### Available Make Commands

Run `make help` to see all available commands:

| Command | Description |
|---------|-------------|
| `make help` | Show all available commands |
| `make up` | Start all services |
| `make down` | Stop all services |
| `make restart` | Restart all services |
| `make status` | Show service status |
| `make health` | Check service health |
| `make logs` | Show all logs |
| `make api-logs` | Show API logs only |
| `make db-logs` | Show database logs |
| `make db-shell` | Connect to PostgreSQL shell |
| `make db-reset` | Reset database (drop and recreate schema) |
| `make migrate-up` | Apply all pending migrations |
| `make migrate-down` | Roll back last migration |
| `make migrate-version` | Show current migration version |
| `make test` | Run all tests (unit + integration) |
| `make test-unit` | Run unit tests only (internal + api) |
| `make test-integration` | Run integration tests (requires PostgreSQL) |
| `make test-race` | Run tests with race detector |
| `make lint` | Run golangci-lint |
| `make mocks` | Generate mocks using mockery |
| `make swagger` | Regenerate Swagger documentation |
| `make clean` | Stop and remove containers |
| `make clean-volumes` | Stop containers and remove volumes |
| `make clean-all` | Stop containers, remove volumes, images, and orphans |
| `make rebuild` | Clean, rebuild, and start |

## API Endpoints

Base path: `/api`

### Authentication

The API uses **PASETO v2** tokens for authentication. Protected endpoints require a valid access token in the `Authorization` header.

All endpoints that require authentication expect the token in the `Authorization`
header using the Bearer scheme. The header value **must** start with the
`Bearer ` prefix (including the trailing space):

```http
Authorization: Bearer <access_token>
```
```http
Authorization: Bearer <refresh_token>
```
Example:

```http
Authorization: Bearer v2.local.5MdAIbOfZhwRJbp1B4dAm0A_8AeCfNyhgJeWonqi_...
```

Requests with a missing or malformed prefix are rejected with
`401 Unauthorized` and body `{"result": "invalid token"}`.

#### Token Lifecycle

1. **Get tokens**: Call `POST /api/user/auth/signup` or `POST /api/user/auth/login`
2. **Use access token**: Include in `Authorization` header for protected endpoints
3. **Refresh tokens**: When access token expires, call `GET /api/user/auth/tokens` with the current refresh token to get a new pair

#### Authentication Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `POST` | `/api/user/auth/signup` | No | Register new account |
| `POST` | `/api/user/auth/login` | No | Login and receive tokens |
| `GET`  | `/api/user/auth/tokens` | Yes | Refresh token pair |

### User Management

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `PUT` | `/api/user/update-password` | Yes | Update password |
| `DELETE` | `/api/user` | Yes | Delete account |

### Volume Alerts (Settings)

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `POST` | `/api/user/settings/add` | Yes | Subscribe to pair + volume alert |
| `PUT` | `/api/user/settings/update-exact-value` | Yes | Update volume threshold |
| `GET` | `/api/user/settings/all-pairs` | Yes | List all subscriptions |
| `GET` | `/api/user/settings/found-volumes` | Yes | List all found volumes |
| `DELETE` | `/api/user/settings?pair=X` | Yes | Remove subscription |

## Swagger Documentation

The project uses [swaggo/swag](https://github.com/swaggo/swag) to generate OpenAPI 2.0 (Swagger) documentation from annotated Go source code.

### Accessing Swagger UI

When the server is running, Swagger UI is available at:

```
http://localhost:8000/docs/swagger/
```

### API Specification

The raw OpenAPI spec files are located in the `docs/` directory:

| File | Description |
|------|-------------|
| `docs/swagger.json` | OpenAPI 2.0 spec (JSON) |
| `docs/swagger.yaml` | OpenAPI 2.0 spec (YAML) |
| `docs/docs.go` | Auto-generated Go bindings |

### Documented Endpoints

The Swagger documentation covers all public and authenticated endpoints:

| Endpoint | Method | Auth | Description |
|----------|--------|------|-------------|
| `/api/user/auth/signup` | POST | No | User registration |
| `/api/user/auth/login` | POST | No | User login |
| `/api/user/auth/tokens` | GET | Yes | Token refresh |
| `/api/user/update-password` | PUT | Yes | Password update |
| `/api/user` | DELETE | Yes | Account deletion |
| `/api/user/settings/add` | POST | Yes | Add volume alert subscription |
| `/api/user/settings/update-exact-value` | PUT | Yes | Update alert threshold |
| `/api/user/settings/all-pairs` | GET | Yes | List subscriptions |
| `/api/user/settings/found-volumes` | GET | Yes | List found volumes |
| `/api/user/settings` | DELETE | Yes | Remove subscription |

### Regenerating Swagger Docs

After modifying API annotations in controller files, regenerate the docs:

```bash
make swagger
```

Or manually:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/app/main.go -o docs
```

### Swagger Annotations Format

Controller functions use swaggo annotations:

```go
// @Summary Brief description
// @Description Detailed description
// @Tags group-name
// @Accept json
// @Produce json
// @Param name body/type true "Description"
// @Success 200 {object} model.Type
// @Failure 400 {object} models.Response
// @Router /path [method]
```

## Configuration

All configuration is done via environment variables in `.env` (root):

| Variable | Description | Default |
|----------|-------------|---------|
| `POSTGRES_HOST` | PostgreSQL host | `localhost` |
| `POSTGRES_PORT` | PostgreSQL port | `5432` |
| `POSTGRES_USER` | Database user | — |
| `POSTGRES_PASSWORD` | Database password | — |
| `POSTGRES_DB` | Database name | `postgres` |
| `POSTGRES_SSL_MODE` | SSL mode | `disable` |
| `SERVER_PORT` | API server port | `8000` |
| `SERVER_MODE` | Run mode (`dev`/`prod`/`test`) | `dev` |
| `CORS_ALLOWED_ORIGINS` | Allowed CORS origins | `*` |
| `PASETO_SYMMETRIC_KEY` | PASETO encryption key (32 chars) | — |
| `CONTEXT_TIMEOUT` | Request timeout | `5s` |
| `ACCESS_TOKEN_LIFETIME` | Access token TTL | `20h` |
| `REFRESH_TOKEN_LIFETIME` | Refresh token TTL | `1200h` |
| `LOGGER_LEVEL` | Log level (`debug`/`info`/`warn`/`error`) | `info` |
| `LOGGER_ENCODING` | Log format (`console`/`json`) | `console` |

## Database

### Schema

- **users** — user accounts with email, password hash, refresh token, session ID
- **exchanges** — supported exchanges (Binance, Bybit)
- **pairs** — trading pairs (BTC/USDT, etc.)
- **exchange_pairs** — many-to-many: exchanges ↔ pairs
- **user_settings** — user volume alert subscriptions

### Migrations

```bash
make migrate-up       # Apply all pending migrations
make migrate-down     # Roll back last migration
make migrate-version  # Show current version
```

### Local Development (without Docker)

1. Start PostgreSQL locally
2. Copy env file:
```bash
cp configs/.env.example .env
# Edit .env: set POSTGRES_HOST=localhost
```
3. Apply migrations:
```bash
make migrate-up
```
4. Run the application:
```bash
go run ./cmd/app
```

## Testing

```bash
make test              # Run all tests (unit + integration)
make test-unit         # Run unit tests only (internal + api)
make test-integration  # Run integration tests (requires PostgreSQL and tests.env)
```

> **Note:** Integration tests read their database settings from the `tests.env`
> file in the project root. Create it from the template if you skipped this step
> during setup:
>
> ```bash
> cp configs/tests.env.example tests.env
> ```
>
> Unit tests (`make test-unit`) do not require `tests.env`.

### Running a specific test

```bash
go test ./internal/service/... -run TestUserService_InsertUser -v
```

### Test Coverage

Generate coverage report:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## Adding a New Exchange

The architecture supports easy addition of new exchanges without modifying core logic:

1. **Create configuration package**:
   - Create `internal/exchange/new_exchange/config.go`
   - Implement `exchange.ExchangeConfigs` interface
   - Define URL formatters and parsers for the new exchange's API format

2. **Register the provider**:
   - Update `internal/app/app.go` to include the new provider in `CompositeConfigs`:
   ```go
   configProvider := exchange.NewCompositeConfigs(
       binance.New(),
       bybit.New(),
       newexchange.New(), // Add your new exchange
   )
   ```

3. **Update validation** (optional):
   - Add the exchange name to `allowedExchanges` map in `internal/service/service.go`

4. **Test**:
   - The new exchange will automatically be picked up by the factory
   - Background workers will start polling its orderbooks

## Graceful Shutdown

The application properly handles shutdown signals:

1. **Signal handling**: Listens for `SIGINT` (Ctrl+C) and `SIGTERM` (Docker/Kubernetes)
2. **HTTP server**: Fiber gracefully stops accepting new connections
3. **Background workers**: All exchange workers check `context.Done()` and exit cleanly
4. **Database**: Connections are closed only after all workers have finished
5. **No data loss**: In-flight operations complete before shutdown

This ensures:
- No orphaned goroutines
- No database connection leaks
- Clean termination in containerized environments

## Development

### Code Quality

```bash
make lint      # Run golangci-lint
make test-race # Check for race conditions
make mocks     # Regenerate mocks after interface changes
```

### Mocks

The project uses [mockery](https://github.com/vektra/mockery) for generating test mocks:

- Public interfaces → `mocks/` subdirectory
- Private interfaces → inpackage mocks with `_test.go` suffix

After changing interfaces, regenerate mocks:

```bash
make mocks
```

### Environment Variables

Never commit `.env` or `tests.env` to the repository. Use `.env.example` files as templates.

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Run tests (`make test`)
5. Run linter (`make lint`)
6. Commit your changes (`git commit -m 'Add amazing feature'`)
7. Push to the branch (`git push origin feature/amazing-feature`)
8. Open a Pull Request

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.

## Acknowledgments

- [Fiber](https://gofiber.io/) - Fast HTTP framework
- [sqlx](https://github.com/jmoiron/sqlx) - Extensions to database/sql
- [Zap](https://github.com/uber-go/zap) - Structured logging
- [PASETO](https://paseto.io/) - Platform-Agnostic Security Tokens
- [mockery](https://github.com/vektra/mockery) - Mock generation tool

## Contact

For questions or feedback, please open an issue on GitHub.
```