# Bandhan Bank - Go Backend Architecture

## 📚 Table of Contents

1. **[🏗️ Project Overview](#️-project-overview)**
2. **[📁 Project Structure](#-project-structure)**
3. **[🏛️ Architecture Concepts](#️-architecture-concepts)**
   - [What is a Modular Monolith?](#what-is-a-modular-monolith)
   - [Benefits and Trade-offs](#benefits-and-trade-offs)
4. **[🏗️ Core Components](#️-core-components)**
   - [Application Entry Points (cmd)](#application-entry-points-cmd)
   - [Business Logic Layer (internal)](#business-logic-layer-internal)
   - [Database Layer (ent)](#database-layer-ent)
   - [Utilities Layer (pkg)](#utilities-layer-pkg)
   - [Configuration Management](#configuration-management)
   - [Containerization (docker)](#containerization-docker)
5. **[📦 Module Organization](#-module-organization)**
   - [Feature Module Structure](#feature-module-structure)
   - [Multi-File Organization](#multi-file-organization)
   - [File Organization Guidelines](#file-organization-guidelines)
6. **[⚡ Background Processing](#-background-processing)**
   - [Job System Architecture](#job-system-architecture)
   - [Module-Specific Jobs](#module-specific-jobs)
   - [Shared Job Infrastructure](#shared-job-infrastructure)
   - [Job Processing Flow](#job-processing-flow)
7. **[⏰ Scheduled Tasks](#-scheduled-tasks)**
   - [Cron Job Architecture](#cron-job-architecture)
   - [Module-Specific Crons](#module-specific-crons)
   - [Shared Cron Infrastructure](#shared-cron-infrastructure)
   - [Cron Execution Flow](#cron-execution-flow)
8. **[🔄 System Integration](#-system-integration)**
   - [Request Lifecycle](#request-lifecycle)
   - [Data Flow Patterns](#data-flow-patterns)
   - [Component Communication](#component-communication)
9. **[💡 Implementation Examples](#-implementation-examples)**
   - [Adding a New Module](#adding-a-new-module-with-jobs-and-crons)
   - [Complex Handler Implementation](#complex-handler-with-multiple-services)
   - [Job Orchestration](#job-orchestration-with-multiple-steps)
10. **[🎯 Best Practices](#-best-practices)**
    - [Module Organization Guidelines](#module-organization-guidelines)
    - [Advanced Patterns](#advanced-patterns-and-best-practices)
    - [Error Handling Strategies](#error-handling-strategies)
11. **[✅ Quick Start Guide](#-quick-start-guide)**
    - [Checklist Coverage](#quick-start-checklist-coverage)
    - [Getting Started Steps](#getting-started-steps)
12. **[📚 Resources](#-resources)**

---

## 🏗️ Project Overview

This document provides a comprehensive guide to the Bandhan Bank Go backend architecture. The architecture follows a **Modular Monolith** pattern, providing the simplicity of a monolith with the organization benefits of microservices.

## 📁 Project Structure

```
bandhan-bank/
│
├── cmd/
│ ├── server/
│ │ └── main.go           # Main API server
│ ├── worker/
│ │ └── main.go           # Background job worker
│ ├── cron/
│ │ └── main.go           # Cron job scheduler
│ └── migrate/
│   └── main.go           # Database migration runner
│
├── internal/             # Application core
│ ├── user/              # Feature module: user management
│ │ ├── handlers/        # Multiple HTTP handlers
│ │ │ ├── auth_handler.go
│ │ │ ├── profile_handler.go
│ │ │ └── admin_handler.go
│ │ ├── services/        # Multiple service layers
│ │ │ ├── user_service.go
│ │ │ ├── profile_service.go
│ │ │ └── admin_service.go
│ │ ├── repositories/    # Multiple repository layers
│ │ │ ├── user_repository.go
│ │ │ └── profile_repository.go
│ │ ├── models/          # Multiple models and DTOs
│ │ │ ├── user.go
│ │ │ ├── profile.go
│ │ │ ├── dtos/
│ │ │ │ ├── user_dto.go
│ │ │ │ ├── profile_dto.go
│ │ │ │ └── admin_dto.go
│ │ │ └── requests/
│ │ │   ├── create_user_request.go
│ │ │   └── update_profile_request.go
│ │ ├── validators/      # Input validation
│ │ │ ├── user_validator.go
│ │ │ └── profile_validator.go
│ │ ├── jobs/           # Module-specific background jobs
│ │ │ ├── welcome_email_job.go
│ │ │ ├── profile_update_job.go
│ │ │ └── user_cleanup_job.go
│ │ └── crons/          # Module-specific cron jobs
│ │   ├── inactive_user_cleanup.go
│ │   └── user_stats_report.go
│ │
│ ├── banking/          # Feature module: banking operations
│ │ ├── handlers/
│ │ │ ├── account_handler.go
│ │ │ ├── transaction_handler.go
│ │ │ └── statement_handler.go
│ │ ├── services/
│ │ │ ├── account_service.go
│ │ │ ├── transaction_service.go
│ │ │ └── balance_service.go
│ │ ├── repositories/
│ │ │ ├── account_repository.go
│ │ │ └── transaction_repository.go
│ │ ├── models/
│ │ │ ├── account.go
│ │ │ ├── transaction.go
│ │ │ └── dtos/
│ │ │   ├── account_dto.go
│ │ │   └── transaction_dto.go
│ │ ├── jobs/           # Banking-specific jobs
│ │ │ ├── statement_generation_job.go
│ │ │ ├── interest_calculation_job.go
│ │ │ └── fraud_detection_job.go
│ │ └── crons/          # Banking-specific crons
│ │   ├── daily_interest_calculation.go
│ │   ├── monthly_statement_generation.go
│ │   └── fraud_monitoring.go
│ │
│ ├── notification/     # Feature module: notifications
│ │ ├── handlers/
│ │ │ ├── email_handler.go
│ │ │ └── sms_handler.go
│ │ ├── services/
│ │ │ ├── email_service.go
│ │ │ ├── sms_service.go
│ │ │ └── template_service.go
│ │ ├── repositories/
│ │ │ └── notification_repository.go
│ │ ├── models/
│ │ │ ├── notification.go
│ │ │ └── dtos/
│ │ │   └── notification_dto.go
│ │ ├── jobs/           # Notification-specific jobs
│ │ │ ├── email_sender_job.go
│ │ │ ├── sms_sender_job.go
│ │ │ └── push_notification_job.go
│ │ └── crons/          # Notification-specific crons
│ │   ├── daily_digest_sender.go
│ │   └── notification_cleanup.go
│ │
│ ├── auth/             # Feature module: authentication
│ │ ├── handlers/
│ │ │ ├── login_handler.go
│ │ │ ├── registration_handler.go
│ │ │ └── password_handler.go
│ │ ├── services/
│ │ │ ├── auth_service.go
│ │ │ ├── jwt_service.go
│ │ │ └── password_service.go
│ │ ├── repositories/
│ │ │ └── auth_repository.go
│ │ ├── models/
│ │ │ ├── session.go
│ │ │ └── dtos/
│ │ │   ├── login_dto.go
│ │ │   └── register_dto.go
│ │ ├── middleware/
│ │ │ ├── jwt_middleware.go
│ │ │ └── rbac_middleware.go
│ │ ├── jobs/           # Auth-specific jobs
│ │ │ ├── password_reset_job.go
│ │ │ └── session_cleanup_job.go
│ │ └── crons/          # Auth-specific crons
│ │   └── expired_session_cleanup.go
│ │
│ ├── shared/           # Shared utilities across modules
│ │ ├── jobs/           # Cross-module job orchestration
│ │ │ ├── job_registry.go      # Register all jobs
│ │ │ ├── job_producer.go      # Job creation utilities
│ │ │ ├── job_consumer.go      # Job processing utilities
│ │ │ └── job_types.go         # Common job type definitions
│ │ ├── crons/          # Cross-module cron orchestration
│ │ │ ├── cron_registry.go     # Register all cron jobs
│ │ │ ├── cron_scheduler.go    # Cron job scheduling
│ │ │ └── cron_types.go        # Common cron definitions
│ │ ├── middleware/     # Shared middleware
│ │ │ ├── cors.go
│ │ │ ├── rate_limit.go
│ │ │ ├── request_id.go
│ │ │ └── logging.go
│ │ └── utils/          # Common utilities
│ │   ├── pagination.go
│ │   ├── validation.go
│ │   └── crypto.go
│ │
│ ├── config/           # Configuration management
│ │ ├── config.go       # Configuration structures
│ │ ├── loader.go       # Environment loading
│ │ └── validator.go    # Config validation
│ │
│ ├── router/           # Route management
│ │ ├── router.go       # Main router setup
│ │ ├── api_v1.go       # API v1 routes
│ │ └── middleware.go   # Route-level middleware
│ │
│ ├── health/           # Health check system
│ │ ├── check.go        # Health check handlers
│ │ ├── database.go     # Database health checks
│ │ └── redis.go        # Redis health checks
│ │
│ └── seeder/           # Database seeding system
│   ├── seed.go         # Main seeding orchestrator
│   ├── user_seeder.go  # User data seeding
│   ├── banking_seeder.go # Banking data seeding
│   └── utils.go        # Seeding utilities
│
├── ent/                # Ent ORM (Database layer)
│ ├── schema/           # Database schema definitions
│ │ ├── user.go
│ │ ├── account.go
│ │ ├── transaction.go
│ │ └── notification.go
│ ├── generate.go       # Code generation entry point
│ └── migrate/          # Generated migration files
│
├── pkg/                # Reusable utility packages
│ ├── logger/           # Structured logging
│ │ ├── logger.go
│ │ └── middleware.go
│ ├── redis/            # Redis client and utilities
│ │ ├── client.go
│ │ └── cache.go
│ ├── response/         # HTTP response utilities
│ │ ├── response.go
│ │ └── errors.go
│ ├── queue/            # Queue utilities (Asynq)
│ │ ├── client.go
│ │ ├── server.go
│ │ └── inspector.go
│ └── errors/           # Custom error types
│   ├── banking_errors.go
│   ├── auth_errors.go
│   └── common_errors.go
│
├── configs/            # Configuration files
│ ├── dev.env          # Development environment
│ ├── staging.env      # Staging environment
│ └── prod.env         # Production environment
│
├── docker/             # Docker configuration
│ ├── Dockerfile        # Main API container
│ ├── Dockerfile.worker # Background worker container
│ ├── Dockerfile.cron   # Cron job container
│ ├── Dockerfile.migrate # Migration container
│ ├── docker-compose.yml     # Main compose file
│ ├── docker-compose.dev.yml # Development compose
│ └── docker-compose.prod.yml # Production compose
│
├── migrations/         # Database migrations
│ ├── atlas.hcl        # Atlas configuration
│ └── versions/        # Migration version files
│
├── scripts/            # Build and deployment scripts
│ ├── bootstrap.sh     # Development setup
│ ├── deploy.sh        # Deployment script
│ └── backup.sh        # Database backup
│
├── .golangci.yml      # Go linting configuration
├── .commitlintrc.json # Commit message linting
├── .pre-commit-config.yaml # Pre-commit hooks
├── Makefile           # Build automation
├── go.mod / go.sum    # Go dependencies
└── README.md          # Project documentation
```

---

## 🏛️ Architecture Concepts

### What is a Modular Monolith?

A **Modular Monolith** is an architectural pattern where we build a single application (monolith) but organize it into clear, well-defined modules. Each module has its own responsibilities and can be developed, tested, and maintained independently while still being part of the same codebase.

### Benefits and Trade-offs

**✅ Benefits:**

- 🎯 **Easier to understand** than microservices for beginners
- 🚀 **Faster development** - no network calls between modules
- 🔧 **Simpler deployment** - one application to deploy
- 📊 **Better performance** - in-memory function calls instead of HTTP requests
- 🛠️ **Easy refactoring** - can split into microservices later if needed
- 💰 **Cost effective** - fewer infrastructure components to manage
- 🔍 **Easier debugging** - single codebase with centralized logging

---

## 🏗️ Core Components

### Application Entry Points (cmd)

```
cmd/
├── server/
│   └── main.go        # Main API server
├── worker/
│   └── main.go        # Background job worker (Asynq)
├── cron/
│   └── main.go        # Cron job scheduler
└── migrate/
    └── main.go        # Database migration runner
```

**Purpose:** Contains multiple entry points for different application components.

**🔄 Multiple Binaries Strategy:**

- **API Server** (`cmd/server/`): Handles HTTP requests
- **Worker** (`cmd/worker/`): Processes background jobs
- **Cron Scheduler** (`cmd/cron/`): Runs scheduled jobs
- **Migration Runner** (`cmd/migrate/`): Handles database migrations

**Example Worker main.go:**

```go
func main() {
    // 1. Load configuration
    // 2. Initialize Redis connection
    // 3. Register job handlers from all modules
    // 4. Start Asynq worker
    // 5. Handle graceful shutdown
}
```

**Example Cron main.go:**

```go
func main() {
    // 1. Load configuration
    // 2. Initialize database connection
    // 3. Register cron jobs from all modules
    // 4. Start cron scheduler
    // 5. Handle graceful shutdown
}
```

### Database Layer (ent)

The `ent/` directory contains your database schema definitions and generated code.

```
ent/
├── schema/           # Database schema definitions
│   ├── user.go
│   ├── account.go
│   ├── transaction.go
│   └── notification.go
├── generate.go       # Code generation entry point
└── migrate/          # Generated migration files
```

**What is Ent?**

- Facebook's entity framework for Go
- Provides type-safe database operations
- Generates Go code from schema definitions
- Handles migrations and relationships

### Utilities Layer (pkg)

The `pkg/` directory contains reusable utility packages that don't contain business logic.

```
pkg/
├── logger/           # Structured logging
├── redis/            # Redis client and utilities
├── response/         # HTTP response utilities
├── queue/            # Queue utilities (Asynq)
└── errors/           # Custom error types
```

**Why separate from internal/?**

- These packages can be reused across different projects
- They don't contain business logic
- They provide infrastructure concerns

### Configuration Management

Configuration is handled through environment variables and structured configuration files.

```
configs/
├── dev.env          # Development environment
├── staging.env      # Staging environment
└── prod.env         # Production environment

internal/config/
├── config.go        # Configuration structures
├── loader.go        # Environment loading
└── validator.go     # Config validation
```

### Containerization (docker)

Multi-container Docker setup for different application components.

```
docker/
├── Dockerfile        # Main API container
├── Dockerfile.worker # Background worker container
├── Dockerfile.cron   # Cron job container
├── Dockerfile.migrate # Migration container
├── docker-compose.yml     # Main compose file
├── docker-compose.dev.yml # Development compose
└── docker-compose.prod.yml # Production compose
```

---

## 📦 Module Organization

### Business Logic Layer (internal)

The `internal/` directory is where your **business logic** lives. This folder is special in Go - code here cannot be imported by external packages.

#### Feature Module Structure

Real applications have complex modules with multiple handlers, services, and DTOs. Here's how to organize them:

**Example: User Module Structure**

```
user/
├── handlers/           # Multiple HTTP handlers
│   ├── auth_handler.go      # Login, logout, register
│   ├── profile_handler.go   # Profile management
│   └── admin_handler.go     # Admin user operations
├── services/           # Multiple service layers
│   ├── user_service.go      # Core user operations
│   ├── profile_service.go   # Profile-specific logic
│   └── admin_service.go     # Admin-specific logic
├── repositories/       # Multiple repository layers
│   ├── user_repository.go   # User CRUD operations
│   └── profile_repository.go # Profile CRUD operations
├── models/            # Domain models and DTOs
│   ├── user.go             # Core user model
│   ├── profile.go          # Profile model
│   ├── dtos/              # Data Transfer Objects
│   │   ├── user_dto.go
│   │   ├── profile_dto.go
│   │   └── admin_dto.go
│   └── requests/          # Request structures
│       ├── create_user_request.go
│       └── update_profile_request.go
├── validators/         # Input validation
│   ├── user_validator.go
│   └── profile_validator.go
├── jobs/              # Module-specific background jobs
│   ├── welcome_email_job.go
│   ├── profile_update_job.go
│   └── user_cleanup_job.go
└── crons/             # Module-specific cron jobs
    ├── inactive_user_cleanup.go
    └── user_stats_report.go
```

**📊 Data Flow in Complex Modules:**

```
HTTP Request → Specific Handler → Specific Service → Repository → Database
                      ↓
HTTP Response ← Specific Handler ← Specific Service ← Repository ← Database
```

### Multi-File Organization

**🎯 When to Split Files:**

1. **Handlers** - Split by functional area:

   - `auth_handler.go` - Authentication endpoints
   - `profile_handler.go` - Profile management endpoints
   - `admin_handler.go` - Administrative endpoints

2. **Services** - Split by business domain:

   - `user_service.go` - Core user business logic
   - `profile_service.go` - Profile-specific business logic
   - `admin_service.go` - Admin-specific business logic

3. **DTOs** - Group by functionality:
   - `dtos/user_dto.go` - User-related DTOs
   - `requests/create_user_request.go` - Request structures

### File Organization Guidelines

**Handlers** - Split when you have more than 3-4 distinct functional areas:

```
handlers/
├── account_handler.go      # Account CRUD operations
├── transaction_handler.go  # Transaction processing
├── statement_handler.go    # Statement generation
└── report_handler.go       # Banking reports
```

**Services** - Split when business logic becomes complex:

```
services/
├── account_service.go      # Core account operations
├── transaction_service.go  # Transaction processing logic
├── balance_service.go      # Balance calculations
├── interest_service.go     # Interest calculations
└── fraud_service.go        # Fraud detection logic
```

**Models/DTOs** - Organize by domain and purpose:

```
models/
├── account.go              # Account domain model
├── transaction.go          # Transaction domain model
├── dtos/
│   ├── account_dto.go      # Account data transfer objects
│   ├── transaction_dto.go  # Transaction DTOs
│   └── statement_dto.go    # Statement DTOs
├── requests/
│   ├── create_account_request.go
│   ├── transfer_request.go
│   └── statement_request.go
└── responses/
    ├── account_response.go
    ├── transaction_response.go
    └── statement_response.go
```

**Jobs** - One job per file with clear naming:

```
jobs/
├── account_creation_job.go      # New account setup
├── transaction_processing_job.go # Process pending transactions
├── statement_generation_job.go  # Generate monthly statements
├── interest_calculation_job.go  # Calculate interest
└── fraud_detection_job.go       # Fraud analysis
```

**Crons** - One cron per file with business context:

```
crons/
├── daily_interest_calculation.go    # Calculate daily interest
├── monthly_statement_generation.go  # Generate monthly statements
├── overdue_payment_reminder.go     # Send overdue reminders
└── fraud_pattern_analysis.go       # Analyze fraud patterns
```

---

---

## ⚡ Background Processing

### Job System Architecture

Each module has its own `jobs/` directory for domain-specific background tasks, while shared infrastructure handles common operations.

### Module-Specific Jobs

Each module has its own `jobs/` directory for domain-specific background tasks:

**User Module Jobs:**

```go
// internal/user/jobs/welcome_email_job.go
type WelcomeEmailJob struct {
    UserID    int    `json:"user_id"`
    Email     string `json:"email"`
    Username  string `json:"username"`
}

func (j *WelcomeEmailJob) Process(ctx context.Context) error {
    // Send welcome email logic
    return nil
}
```

**Banking Module Jobs:**

```go
// internal/banking/jobs/statement_generation_job.go
type StatementGenerationJob struct {
    AccountID int       `json:"account_id"`
    Month     time.Time `json:"month"`
}

func (j *StatementGenerationJob) Process(ctx context.Context) error {
    // Generate monthly statement logic
    return nil
}
```

### Shared Job Infrastructure

```
shared/jobs/
├── job_registry.go    # Register all module jobs
├── job_producer.go    # Job creation utilities
├── job_consumer.go    # Job processing utilities
└── job_types.go       # Common job interfaces
```

**Example Job Registry:**

```go
// internal/shared/jobs/job_registry.go
func RegisterAllJobs(server *asynq.Server) {
    // Register user module jobs
    server.HandleFunc(user.WelcomeEmailJobType, user.ProcessWelcomeEmail)
    server.HandleFunc(user.ProfileUpdateJobType, user.ProcessProfileUpdate)

    // Register banking module jobs
    server.HandleFunc(banking.StatementJobType, banking.ProcessStatement)
    server.HandleFunc(banking.FraudDetectionJobType, banking.ProcessFraudDetection)

    // Register notification module jobs
    server.HandleFunc(notification.EmailJobType, notification.ProcessEmail)
    server.HandleFunc(notification.SMSJobType, notification.ProcessSMS)
}
```

---

---

## ⏰ Scheduled Tasks

### Cron Job Architecture

Each module can have scheduled tasks organized in dedicated `crons/` directories.

### Module-Specific Crons

Each module can have scheduled tasks:

**Banking Module Crons:**

```go
// internal/banking/crons/daily_interest_calculation.go
type DailyInterestCalculation struct {
    bankingService *services.BankingService
}

func (c *DailyInterestCalculation) Run() {
    // Calculate daily interest for all accounts
    c.bankingService.CalculateDailyInterest()
}

func (c *DailyInterestCalculation) Schedule() string {
    return "0 2 * * *" // Run at 2 AM every day
}
```

**User Module Crons:**

```go
// internal/user/crons/inactive_user_cleanup.go
type InactiveUserCleanup struct {
    userService *services.UserService
}

func (c *InactiveUserCleanup) Run() {
    // Clean up inactive users
    c.userService.CleanupInactiveUsers()
}

func (c *InactiveUserCleanup) Schedule() string {
    return "0 3 * * 0" // Run at 3 AM every Sunday
}
```

### Shared Cron Infrastructure

```
shared/crons/
├── cron_registry.go   # Register all module crons
├── cron_scheduler.go  # Cron job scheduling
└── cron_types.go      # Common cron interfaces
```

**Example Cron Registry:**

```go
// internal/shared/crons/cron_registry.go
func RegisterAllCrons(scheduler *cron.Cron) {
    // Register banking crons
    scheduler.AddFunc("0 2 * * *", banking.DailyInterestCalculation)
    scheduler.AddFunc("0 1 1 * *", banking.MonthlyStatementGeneration)

    // Register user crons
    scheduler.AddFunc("0 3 * * 0", user.InactiveUserCleanup)
    scheduler.AddFunc("0 4 * * *", user.UserStatsReport)

    // Register notification crons
    scheduler.AddFunc("0 8 * * *", notification.DailyDigestSender)
}
```

---

### 2.4 Docker Multi-Service Architecture

Based on the checklist, we have multiple Docker containers:

```
docker/
├── Dockerfile          # Main API server
├── Dockerfile.worker   # Background job worker
├── Dockerfile.cron     # Cron job scheduler
├── Dockerfile.migrate  # Database migrations
├── docker-compose.yml  # Main compose file
├── docker-compose.dev.yml  # Development setup
└── docker-compose.prod.yml # Production setup
```

---

## 🔄 System Integration

### Request Lifecycle

1. **HTTP Request** arrives at the server
2. **Router** (`internal/router/`) matches URL to specific handler
3. **Middleware** (`internal/shared/middleware/`) runs (auth, logging, etc.)
4. **Specific Handler** (e.g., `internal/user/handlers/profile_handler.go`) processes request
5. **Specific Service** (e.g., `internal/user/services/profile_service.go`) applies business logic
6. **Repository** interacts with database
7. **Background Job** may be queued (e.g., profile update notification)
8. **Response** is sent back to client

### Job Processing Flow

1. **Service** creates a job using `shared/jobs/job_producer.go`
2. **Job** is queued in Redis
3. **Worker Process** (`cmd/worker/main.go`) picks up the job
4. **Job Registry** routes job to appropriate module handler
5. **Module Job Handler** processes the job
6. **Job** completion is logged and monitored

### Cron Execution Flow

1. **Cron Scheduler** (`cmd/cron/main.go`) starts
2. **Cron Registry** registers all module cron jobs
3. **Scheduled Time** triggers specific cron job
4. **Module Cron Handler** executes the scheduled task
5. **Completion** is logged and monitored

---

## 🎯 Best Practices

### 1. **Organize by Feature, Not by Layer**

- Group related functionality together
- Each module should be self-contained
- Avoid deep nesting of directories

### 2. **Split Files by Responsibility**

- **Handlers**: Split by functional area (auth, profile, admin)
- **Services**: Split by business domain
- **DTOs**: Group by related operations
- **Jobs**: One job per file with clear naming

### 3. **Job Organization**

- Keep module-specific jobs in module directories
- Use shared infrastructure for common job operations
- Name jobs clearly: `{module}_{action}_job.go`

### 4. **Cron Job Organization**

- Module-specific crons in module directories
- Use shared scheduler for registration
- Clear scheduling comments with business context

### 5. **Docker Strategy**

- Separate containers for different concerns
- API, Worker, and Cron can scale independently
- Use multi-stage builds for optimization

### 6. **Error Handling Across Components**

- Consistent error handling in all layers
- Job failure handling and retry mechanisms
- Cron job error logging and alerting

---

## 📚 Resources

### Documentation Links

- **Go Best Practices**: https://go.dev/doc/effective_go
- **Gin Framework**: https://gin-gonic.com/docs/
- **Ent Framework**: https://entgo.io/docs/getting-started
- **Asynq Documentation**: https://github.com/hibiken/asynq
- **Cron Expression Guide**: https://crontab.guru/
- **Docker Compose**: https://docs.docker.com/compose/

### Architecture References

- **Clean Architecture**: https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html
- **Modular Monoliths**: https://www.kamilgrzybek.com/design/modular-monolith-primer/
- **Domain-Driven Design**: https://martinfowler.com/bliki/DomainDrivenDesign.html

### Related Files

- **[QUICK_START_CHECKLIST.md](./QUICK_START_CHECKLIST.md)** - Step-by-step setup guide
- **Makefile** - Build and development automation
- **docker-compose.yml** - Local development environment

## 🎉 Conclusion

This architecture provides a robust foundation for building complex, scalable Go applications with proper separation of concerns, background job processing, scheduled tasks, and multi-service deployment capabilities. The modular monolith approach offers the perfect balance between simplicity and scalability for banking applications.

---

## ✅ Quick Start Guide

### Quick Start Checklist Coverage

This architecture addresses all major points from the [QUICK_START_CHECKLIST.md](./QUICK_START_CHECKLIST.md):

#### ✅ Project Setup & Structure

- **Multiple entry points** (`cmd/` with server, worker, cron, migrate)
- **Modular feature organization** with multiple files per layer
- **Comprehensive dependency management** with clear separation

### ✅ API & Database Setup

- **Gin server configuration** with proper middleware
- **Ent ORM integration** with schema management
- **Redis caching** with utilities in `pkg/redis/`
- **Database migrations** with Atlas support

### ✅ Authentication & Security

- **JWT authentication** in `auth/` module
- **Input validation** with dedicated validators per module
- **Rate limiting** and security middleware
- **RBAC implementation** with role-based access control

### ✅ Background Jobs & Scheduling

- **Asynq integration** with module-specific job organization
- **Cron job management** with robfig/cron
- **Job monitoring** with Asynqmon in Docker Compose
- **Graceful shutdown** handling for all services

### ✅ Docker & Deployment

- **Multi-container setup** (API, Worker, Cron, Migration)
- **Development and production** Docker Compose files
- **Health checks** and monitoring
- **Proper networking** and volume management

### ✅ Code Quality & Tooling

- **Linting configuration** with `.golangci.yml`
- **Pre-commit hooks** and conventional commits
- **Makefile automation** for common tasks
- **Testing strategy** across all layers

---

## 💡 Implementation Examples

### Example 1: Adding a New Module with Jobs and Crons

Let's walk through adding a **Loan Management** module:

**Step 1: Create Module Structure**

```bash
mkdir -p internal/loan/{handlers,services,repositories,models/{dtos,requests},validators,jobs,crons}
```

**Step 2: Define Module Jobs**

```go
// internal/loan/jobs/loan_approval_job.go
package jobs

import (
    "context"
    "github.com/hibiken/asynq"
)

const (
    TypeLoanApproval = "loan:approval"
)

type LoanApprovalJob struct {
    LoanID     int    `json:"loan_id"`
    ApproverID int    `json:"approver_id"`
    Amount     float64 `json:"amount"`
}

func NewLoanApprovalJob(loanID, approverID int, amount float64) *asynq.Task {
    payload := LoanApprovalJob{
        LoanID:     loanID,
        ApproverID: approverID,
        Amount:     amount,
    }
    return asynq.NewTask(TypeLoanApproval, payload)
}

func HandleLoanApproval(ctx context.Context, task *asynq.Task) error {
    var job LoanApprovalJob
    if err := json.Unmarshal(task.Payload(), &job); err != nil {
        return err
    }

    // Process loan approval logic
    // - Send notification to borrower
    // - Update loan status
    // - Generate approval documents
    // - Log audit trail

    return nil
}
```

**Step 3: Define Module Crons**

```go
// internal/loan/crons/overdue_loan_checker.go
package crons

import (
    "context"
    "internal/loan/services"
)

type OverdueLoanChecker struct {
    loanService *services.LoanService
}

func NewOverdueLoanChecker(loanService *services.LoanService) *OverdueLoanChecker {
    return &OverdueLoanChecker{
        loanService: loanService,
    }
}

func (c *OverdueLoanChecker) Run() {
    ctx := context.Background()

    // Find overdue loans
    overdueLoans, err := c.loanService.GetOverdueLoans(ctx)
    if err != nil {
        // Log error
        return
    }

    // Process each overdue loan
    for _, loan := range overdueLoans {
        // Queue penalty calculation job
        // Queue notification job
        // Update loan status
    }
}

func (c *OverdueLoanChecker) Schedule() string {
    return "0 9 * * *" // Run daily at 9 AM
}
```

**Step 4: Register Jobs and Crons**

```go
// internal/shared/jobs/job_registry.go
func RegisterAllJobs(server *asynq.Server) {
    // ... existing registrations ...

    // Register loan module jobs
    server.HandleFunc(loan.TypeLoanApproval, loan.HandleLoanApproval)
    server.HandleFunc(loan.TypeLoanRejection, loan.HandleLoanRejection)
    server.HandleFunc(loan.TypeLoanDisbursement, loan.HandleLoanDisbursement)
}

// internal/shared/crons/cron_registry.go
func RegisterAllCrons(scheduler *cron.Cron) {
    // ... existing registrations ...

    // Register loan module crons
    scheduler.AddFunc("0 9 * * *", loanCrons.OverdueLoanChecker.Run)
    scheduler.AddFunc("0 10 1 * *", loanCrons.MonthlyLoanReport.Run)
}
```

### Example 2: Complex Handler with Multiple Services

```go
// internal/banking/handlers/transaction_handler.go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "internal/banking/services"
    "internal/banking/models/requests"
    "internal/shared/jobs"
)

type TransactionHandler struct {
    transactionService *services.TransactionService
    balanceService     *services.BalanceService
    fraudService       *services.FraudService
    jobProducer        *jobs.JobProducer
}

func NewTransactionHandler(
    transactionService *services.TransactionService,
    balanceService *services.BalanceService,
    fraudService *services.FraudService,
    jobProducer *jobs.JobProducer,
) *TransactionHandler {
    return &TransactionHandler{
        transactionService: transactionService,
        balanceService:     balanceService,
        fraudService:       fraudService,
        jobProducer:        jobProducer,
    }
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
    var req requests.CreateTransactionRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 1. Validate transaction
    if err := h.validateTransaction(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 2. Check for fraud
    isFraud, err := h.fraudService.CheckTransaction(req.ToTransaction())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "fraud check failed"})
        return
    }

    if isFraud {
        // Queue fraud investigation job
        h.jobProducer.QueueFraudInvestigation(req.AccountID, req.Amount)
        c.JSON(http.StatusForbidden, gin.H{"error": "transaction blocked"})
        return
    }

    // 3. Process transaction
    transaction, err := h.transactionService.CreateTransaction(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    // 4. Update balance
    if err := h.balanceService.UpdateBalance(transaction.AccountID, transaction.Amount); err != nil {
        // Rollback transaction and return error
        h.transactionService.RollbackTransaction(transaction.ID)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "balance update failed"})
        return
    }

    // 5. Queue post-transaction jobs
    h.jobProducer.QueueTransactionNotification(transaction.ID)
    h.jobProducer.QueueBalanceUpdate(transaction.AccountID)

    c.JSON(http.StatusCreated, transaction)
}
```

### Example 3: Job Orchestration with Multiple Steps

```go
// internal/banking/jobs/loan_disbursement_job.go
package jobs

import (
    "context"
    "fmt"
    "github.com/hibiken/asynq"
)

type LoanDisbursementJob struct {
    LoanID    int     `json:"loan_id"`
    Amount    float64 `json:"amount"`
    AccountID int     `json:"account_id"`
}

func HandleLoanDisbursement(ctx context.Context, task *asynq.Task) error {
    var job LoanDisbursementJob
    if err := json.Unmarshal(task.Payload(), &job); err != nil {
        return fmt.Errorf("failed to unmarshal job: %w", err)
    }

    // Step 1: Create disbursement transaction
    transactionID, err := createDisbursementTransaction(ctx, job.LoanID, job.Amount, job.AccountID)
    if err != nil {
        return fmt.Errorf("failed to create transaction: %w", err)
    }

    // Step 2: Update loan status
    if err := updateLoanStatus(ctx, job.LoanID, "DISBURSED"); err != nil {
        // Rollback transaction
        rollbackTransaction(ctx, transactionID)
        return fmt.Errorf("failed to update loan status: %w", err)
    }

    // Step 3: Queue follow-up jobs
    producer := getJobProducer()

    // Queue email notification
    producer.QueueEmailNotification(job.LoanID, "loan_disbursed")

    // Queue SMS notification
    producer.QueueSMSNotification(job.AccountID, fmt.Sprintf("Loan amount $%.2f has been disbursed", job.Amount))

    // Queue first EMI reminder (30 days from now)
    producer.QueueEMIReminder(job.LoanID, time.Now().AddDate(0, 1, 0))

    return nil
}
```

---

## 📋 Module Organization Guidelines

### When to Create Multiple Files in a Module

**Handlers** - Split when you have more than 3-4 distinct functional areas:

```
handlers/
├── account_handler.go      # Account CRUD operations
├── transaction_handler.go  # Transaction processing
├── statement_handler.go    # Statement generation
└── report_handler.go       # Banking reports
```

**Services** - Split when business logic becomes complex:

```
services/
├── account_service.go      # Core account operations
├── transaction_service.go  # Transaction processing logic
├── balance_service.go      # Balance calculations
├── interest_service.go     # Interest calculations
└── fraud_service.go        # Fraud detection logic
```

**Models/DTOs** - Organize by domain and purpose:

```
models/
├── account.go              # Account domain model
├── transaction.go          # Transaction domain model
├── dtos/
│   ├── account_dto.go      # Account data transfer objects
│   ├── transaction_dto.go  # Transaction DTOs
│   └── statement_dto.go    # Statement DTOs
├── requests/
│   ├── create_account_request.go
│   ├── transfer_request.go
│   └── statement_request.go
└── responses/
    ├── account_response.go
    ├── transaction_response.go
    └── statement_response.go
```

**Jobs** - One job per file with clear naming:

```
jobs/
├── account_creation_job.go      # New account setup
├── transaction_processing_job.go # Process pending transactions
├── statement_generation_job.go  # Generate monthly statements
├── interest_calculation_job.go  # Calculate interest
└── fraud_detection_job.go       # Fraud analysis
```

**Crons** - One cron per file with business context:

```
crons/
├── daily_interest_calculation.go    # Calculate daily interest
├── monthly_statement_generation.go  # Generate monthly statements
├── overdue_payment_reminder.go     # Send overdue reminders
└── fraud_pattern_analysis.go       # Analyze fraud patterns
```

---

## 🛠️ Advanced Patterns and Best Practices

### 1. Job Chaining and Orchestration

```go
// Chain multiple jobs together
func (p *JobProducer) ProcessLoanApplication(loanID int) error {
    // Step 1: Credit check (immediate)
    task1 := NewCreditCheckJob(loanID)
    if _, err := p.client.Enqueue(task1); err != nil {
        return err
    }

    // Step 2: Document verification (after 1 minute)
    task2 := NewDocumentVerificationJob(loanID)
    if _, err := p.client.Enqueue(task2, asynq.ProcessIn(1*time.Minute)); err != nil {
        return err
    }

    // Step 3: Manual review (after 1 hour)
    task3 := NewManualReviewJob(loanID)
    if _, err := p.client.Enqueue(task3, asynq.ProcessIn(1*time.Hour)); err != nil {
        return err
    }

    return nil
}
```

### 2. Cron Job with Error Handling and Monitoring

```go
// internal/banking/crons/daily_interest_calculation.go
type DailyInterestCalculation struct {
    bankingService *services.BankingService
    logger         *zerolog.Logger
    metrics        *metrics.Metrics
}

func (c *DailyInterestCalculation) Run() {
    startTime := time.Now()
    c.logger.Info().Msg("Starting daily interest calculation")

    defer func() {
        duration := time.Since(startTime)
        c.metrics.RecordCronDuration("daily_interest_calculation", duration)
        c.logger.Info().Dur("duration", duration).Msg("Daily interest calculation completed")
    }()

    // Process interest calculation
    accounts, err := c.bankingService.GetActiveAccounts()
    if err != nil {
        c.logger.Error().Err(err).Msg("Failed to get active accounts")
        c.metrics.IncrementCronError("daily_interest_calculation")
        return
    }

    processed := 0
    failed := 0

    for _, account := range accounts {
        if err := c.bankingService.CalculateInterest(account.ID); err != nil {
            c.logger.Error().Err(err).Int("account_id", account.ID).Msg("Failed to calculate interest")
            failed++
        } else {
            processed++
        }
    }

    c.logger.Info().
        Int("processed", processed).
        Int("failed", failed).
        Msg("Interest calculation summary")

    c.metrics.RecordCronResult("daily_interest_calculation", processed, failed)
}
```

### 3. Module-Specific Error Handling

```go
// pkg/errors/banking_errors.go
package errors

import "errors"

var (
    ErrInsufficientBalance = errors.New("insufficient balance")
    ErrAccountNotFound     = errors.New("account not found")
    ErrInvalidTransaction  = errors.New("invalid transaction")
    ErrAccountSuspended    = errors.New("account suspended")
    ErrDailyLimitExceeded  = errors.New("daily limit exceeded")
)

// Banking-specific error types
type BankingError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

func (e *BankingError) Error() string {
    return e.Message
}

func NewBankingError(code, message, details string) *BankingError {
    return &BankingError{
        Code:    code,
        Message: message,
        Details: details,
    }
}
```

### Error Handling Strategies

1. **Consistent Error Types**: Use module-specific error types for better error handling
2. **Error Wrapping**: Use `fmt.Errorf("context: %w", err)` to wrap errors with context
3. **Graceful Degradation**: Handle errors gracefully without breaking the entire system
4. **Logging**: Log errors appropriately at each layer
5. **Recovery**: Implement recovery mechanisms for critical operations

This enhanced architecture provides a comprehensive foundation for building complex, maintainable banking applications with proper separation of concerns, robust job processing, and scalable cron job management.
