# Go Scheduler

A cloud-native scheduler service built with Go, following Clean Architecture principles. Designed to handle scheduled tasks with support for HTTP targets, retry policies, multi-tenancy, and observability.

## Features

- **Cron-based Scheduling**: Support for standard cron expressions with timezone awareness
- **HTTP Task Execution**: Execute HTTP requests with configurable methods, headers, and bodies
- **Retry Policies**: Configurable retry with exponential backoff and maximum attempt limits
- **Multi-Tenancy**: Isolated queues per tenant with configurable priorities
- **Deduplication**: Idempotency support and unique task windows
- **Execution History**: Complete audit trail of task executions
- **Security**: HMAC signatures for webhook verification and domain allowlists
- **Observability**: Prometheus metrics and Asynq monitoring dashboard
- **API Control**: RESTful API to manage schedules (create, update, pause, resume, run now)

## Architecture

This project follows Domain-Driven Design (DDD) and Clean Architecture principles:

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   delivery      │───▶│    usecase       │───▶│    domain       │
│   (HTTP, Worker)│    │  (Business Logic)│    │  (Entities &   │
└─────────────────┘    └──────────────────┘    │   Interfaces)   │
                                              └─────────────────┘
                                                       │
                                                       ▼
                                          ┌─────────────────────┐
                                          │   repository        │
                                          │ (Postgres, Redis)   │
                                          └─────────────────────┘
```

**Key Layers:**
- **Domain**: Core business entities and rules (Schedule, Execution, etc.)
- **Usecase**: Application-specific business logic
- **Delivery**: External interfaces (HTTP API, Workers, Scheduler)
- **Repository**: Data persistence implementations
- **Config**: Shared configuration management

## Stack

- **Language**: Go 1.21+
- **Web Framework**: Echo v4
- **Database**: PostgreSQL 16
- **Message Queue**: Redis with Asynq
- **Cron Library**: robfig/cron v3
- **Observability**: Prometheus metrics, Asynqmon dashboard
- **Logging**: Zap logger

## Quick Start

### Prerequisites

- Go 1.21+
- Docker and Docker Compose
- Make sure you have the required dependencies installed: `go mod tidy`

### Running with Docker Compose

```bash
# Start all services
docker-compose up -d

# The services will be available at:
# - API: http://localhost:8080
# - AsynqMon: http://localhost:8081
# - PostgreSQL: localhost:5432
# - Redis: localhost:6379
```

### Running Locally

1. Start PostgreSQL and Redis:

```bash
docker-compose up postgres redis -d
```

2. Run the application:

```bash
go run main.go
```

## API Endpoints

- `POST /v1/schedules` — Create a new schedule
- `PUT /v1/schedules/{id}` — Update an existing schedule
- `POST /v1/schedules/{id}:pause` — Pause a schedule
- `POST /v1/schedules/{id}:resume` — Resume a paused schedule
- `POST /v1/schedules/{id}:runNow` — Execute a schedule immediately
- `GET /v1/schedules` — List schedules with filtering
- `GET /v1/schedules/{schedule_id}/executions` — List execution history for a schedule

## Configuration

The application can be configured via `configs/app.yaml` or environment variables. Key configuration options include:

- Database connection settings
- Redis connection settings
- Worker concurrency and queue weights
- Security settings (HMAC keys, allowlisted domains)
- Observability settings

## Development

### Project Structure

This project follows Domain-Driven Design (DDD) principles with a clean architecture:

```
├── cmd/                    # Application entry points
│   └── server/            # Main server application
│       └── main.go        # Application bootstrap
├── internal/              # Private application code
│   ├── domain/           # Domain entities and business rules
│   ├── usecase/          # Application business logic
│   ├── delivery/         # Delivery/Interface layer
│   │   ├── http/         # Echo HTTP handlers
│   │   ├── worker/       # Asynq task handlers
│   │   └── scheduler/    # Cron scheduler
│   └── repository/       # Data persistence layer
│       ├── postgres/     # PostgreSQL implementations
│       └── redis/        # Redis implementations
├── pkg/                   # Public libraries
│   └── config/           # Configuration management
├── configs/              # Configuration files
└── migrations/           # Database migrations
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the terms found in the LICENSE file.