# Go Backend Production Checklist

### Project Setup

- [ ] **Run initial setup commands**
  - [ ] `make bootstrap` - install all dev dependencies
  - [ ] `make generate` - generate code (Ent, etc.)
- [ ] **Create Project Structure**
  - [ ] Review the [APPLICATION ARCHITECTURE.md](./APPLICATION%20ARCHITECTURE.md) for detailed project structure explanation
  - [ ] Follow the modular monolith pattern with feature-based organization
  - [ ] Set up multiple entry points: `cmd/server/`, `cmd/worker/`, `cmd/cron/`, `cmd/migrate/`
- [ ] **Core Dependencies Setup**
  - Gin Framework: `github.com/gin-gonic/gin@v1.9.1`
  - Zerolog: `github.com/rs/zerolog@v1.29.1`
  - Ent ORM: `entgo.io/ent@v0.12.3`
  - Go-Redis: `github.com/redis/go-redis/v9@v9.0.5`

### Basic API Setup

- [ ] **Start development environment**
  - [ ] `make dev` - start the dev server
- [ ] **Gin Server Setup** (`cmd/server/main.go`)
  - HTTP server with graceful shutdown
  - Basic middleware (CORS, Request ID, Logging)
  - Health check endpoints
- [ ] **Zerolog Integration**
  - Structured JSON logging configuration
  - Gin-Zerolog middleware integration
  - Log levels and sampling setup
- [ ] **Configuration System**
  - Environment-based config loading
  - Validation with struct tags
  - Secret management strategy
- [ ] **Test and format code**
  - [ ] `make fmt` - format code

### Database & Caching

- [ ] **Setup database and run migrations**

  - [ ] `make migrate-up` - apply database migrations
  - [ ] `make migrate-down` - rollback database migrations
  - [ ] `make migrate-status` - show the status of the migrations
  - [ ] `make migrate-create` - create a new migration
  - [ ] `make migrate-force` - force a migration to run
  - [ ] `make migrate-up` - apply the next migration
  - [ ] `make migrate-down` - rollback the last migration
  - [ ] `make migrate-redo` - redo the last migration
  - [ ] `make seed` - populate database with test data

- [ ] **Ent ORM Configuration**
  - Initialize Ent schema
  - Create basic entities (User, Auth, etc.)
  - Database connection with pooling
- [ ] **Redis Integration**
  - Connection setup with health checks
  - Basic caching patterns implementation
  - Session storage configuration (if needed)

### Authentication & Security

- [ ] **JWT Authentication Setup**
  - Package: `github.com/golang-jwt/jwt/v5@v5.0.0`
  - JWT middleware implementation
  - Basic RBAC configuration
- [ ] **Input Validation**
  - Package: `github.com/go-playground/validator/v10@v10.14.1`
  - Request validation middleware
  - Custom validation rules
- [ ] **Rate Limiting**
  - Package: `github.com/gin-contrib/rate-limit@v0.0.2`
  - Rate limiting middleware
  - Different limits for different endpoints
- [ ] **Security Headers & HTTPS**
  - Security headers middleware
  - HTTPS configuration
  - CORS policy setup
- [ ] **Run security checks**
  - [ ] `make lint` - run code linting
  - [ ] `make security-scan` - check for vulnerabilities
    - Go source code security scan (gosec)
    - Dependency vulnerability check (govulncheck)

### Monitoring & Observability

- [ ] **Prometheus Metrics (Optional)**
  - Package: `github.com/prometheus/client_golang@v1.16.0`
  - Custom business metrics
  - HTTP metrics middleware
  - Performance profiling endpoints
- [ ] **Error Handling & Responses**
  - Standardized error response format
  - Error logging and tracking
  - Error recovery middleware
- [ ] **Run performance tests**
  - [ ] `make test` - run tests

### Docker Compose Configuration and Containerization

- [ ] **Start infrastructure services**

  - [ ] Main API Dockerfile (`Dockerfile`)
    - Multi-stage build (build → runtime)
    - Go binary compilation
    - Minimal runtime image (alpine/distroless)
    - Security user setup (non-root)
    - Health check endpoint
  - [ ] Worker Dockerfile (`Dockerfile.worker`) (Package: `github.com/hibiken/asynq@v0.24.1`)
    - Asynq consumer binary
    - Background job processing
    - Queue connection configuration
    - Graceful shutdown handling
    - Basic Rate limiting
  - [ ] Cron Dockerfile (`Dockerfile.cron`) (Package: `github.com/robfig/cron/v3@v3.0.1`)
    - Cron job scheduler binary
    - Timezone configuration
    - Job scheduling setup
  - [ ] Migration Dockerfile (`Dockerfile.migrate`)
    - Atlas CLI or golang-migrate binary
    - Database migration scripts
    - Connection retry logic
    - Migration rollback capability

- [ ] **Main Compose File (docker-compose.yml)**

  - API service configuration
  - Worker service configuration
  - Cron service configuration
  - Database service (PostgreSQL)
  - Redis service
  - Networking setup
  - Volume configurations
  - Environment variables
  - Health checks
  - Restart policies

- [ ] **Development Compose (docker-compose.dev.yml)**

  - Hot reload setup (Air)
  - Development database
  - Debug ports exposed
  - Volume mounts for code
  - Development environment variables

- [ ] **Production Compose (docker-compose.prod.yml)**

  - Production optimized settings
  - Resource limits
  - Logging configuration
  - Security settings
  - Production environment variables

- [ ] **Docker Compose Commands**
  - [ ] `make compose-up` - start all services
  - [ ] `make compose-down` - stop all services
  - [ ] `make compose-logs` - view service logs
  - [ ] `make compose-restart` - restart all services
  - [ ] `make compose-build` - build all services
  - [ ] `make compose-pull` - pull all services
  - [ ] `make compose-exec` - execute a command in a container
  - [ ] `make compose-run` - run a command in a container
  - [ ] `make compose-ps` - list all services
  - [ ] `make compose-top` - display the running processes
  - [ ] `make compose-stats` - display statistics
  - [ ] `make compose-events` - listen for container events

### Build & Task Automation

- [ ] **Setup development tools**
  - [ ] `make bootstrap` - install all dev dependencies
- [ ] **Makefile/Taskfile Configuration**
  - Essential commands: bootstrap, generate, fmt, lint, vet, test, coverage
  - Build commands: build-api, build-worker, docker-build, clean
  - Dev commands: compose-up, compose-down, logs, dev
- [ ] **Code Quality Tools**
  - `.golangci.yml` configuration
  - `gofumpt`, `goimports` integration
  - Pre-commit hooks setup
- [ ] **Run code quality checks**
  - [ ] `make fmt` - format code
  - [ ] `make lint` - run all code quality checks

### Advanced Infrastructure

- [ ] **Start development infrastructure**
  - [ ] `make compose-up` - start all services
- [ ] **Docker Compose Configuration**
  - Services: postgres, redis, asynqmon, pgadmin, mailhog
  - Proper networking, volumes, and health checks
- [ ] **Database Tooling**
  - `ent/` schema directory organization
  - `migrations/` auto-managed via Atlas
  - `.atlasconfig.hcl` configuration
- [ ] **Jobs & Queues Monitoring**
  - `asynqmon` via Docker in compose
  - Queued job definitions organization

### Git Workflow & Release

- [ ] **Git Workflow Setup**
  - `.husky/` directory with `commit-msg` hook
  - `.commitlintrc.json` for conventional commits
  - `.pre-commit-config.yaml` configuration
  - `.editorconfig` for consistent formatting
- [ ] **Release Pipeline**
  - `.goreleaser.yml` configuration
  - `cosign.key` integration for binary signing
  - SBOM generation setup
  - Auto-generated `CHANGELOG.md`
- [ ] **Create release**
  - [ ] `make release` - create tagged release
