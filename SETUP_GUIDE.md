# 🛠️ Developer Setup Guide — Bank Backend Base

This guide walks you through setting up the **Bank Backend Base**, a Go project using Docker with modular architecture, Ent, Goose, and Kerberos + LDAP authentication.

---

## 📁 Project Structure

```
internal/
  └── <module>/
      ├── handlers/
      ├── services/
      ├── repositories/
      ├── routes/
      ├── jobs/
      ├── middlewares/
      ├── cron/
      └── dto/
```

Each module is scaffolded automatically with proper logging, structure, and wiring.

---

## 📦 Prerequisites

Install the following:

| Tool         | Version / Notes                 |
| ------------ | ------------------------------- |
| Go           | 1.20+ (uses 1.24.4 toolchain)   |
| Docker       | Engine & Compose                |
| Make         | Standard GNU make               |
| Node.js      | Required for commit linting     |
| Python (pip) | Required for `pre-commit` hooks |

---

## 🚀 Getting Started (Development)

```bash
git clone https://github.com/ZethicTech/bank-backend-base.git
cd bank-backend-base

make bootstrap          # Install dependencies and tools
make compose-up-dev     # Start MySQL, Redis, and services in dev
make run-dev            # Run the server with Air hot reload
```

---

## 🧪 Testing

```bash
make test
```

---

## 🧬 Module Scaffolding

To scaffold a new feature/module:

```bash
make scaffold-module
```

You’ll be prompted for a module name (e.g. `user_profile`), and the following files will be created:

```
internal/user_profile/
├── handlers/user_profile_handler.go
├── services/user_profile_service.go
├── repositories/user_profile_repository.go
├── routes/user_profile_routes.go
├── jobs/user_profile_job.go
├── middlewares/user_profile_middleware.go
├── cron/cron.go
└── dto/user_profile_dto.go
```

Each part is set up with Zerolog logging and dependency injection using `NewXXX()` constructors.

---

## ✨ JSON Naming Convention

All **request and response payloads** must use **`camelCase`** for JSON field names.

> ⚠️ Avoid using `snake_case` in any API payloads.

This ensures compatibility and ease of use across frontends, especially in JavaScript and TypeScript environments.

### ✅ Example (Correct)
```json
{
  "firstName": "Alice",
  "lastName": "Smith",
  "emailAddress": "alice@example.com"
}
```

---

## 🏗️ Build Commands

```bash
make build           # Build server binary
make build-cron      # Build cron service
make build-worker    # Build background worker
```

---

## 📄 Migrations (Goose + MySQL)

Install Goose if you haven’t:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

**Common commands:**

```bash
make migration-create      # Interactive migration file creation
make migration-up          # Apply all up migrations
make migration-down        # Rollback last migration
make migration-reset       # Reset (down + up)
```

---

## 💪 Docker Usage

### Start/Stop Dev Environment

```bash
make compose-up-dev
make compose-down-dev
```

### Production Containers

```bash
make compose-up-prod
make compose-down-prod
```

### Logs

```bash
make compose-logs-server-dev
make compose-logs-worker-dev
make compose-logs-cron-dev
```

---

## 🔐 LDAP & Kerberos Setup

This project supports LDAP+Kerberos authentication for SSO integration.

### Full Setup (Recommended)

```bash
make kerberos-full-setup
```

This includes:

- Seeding Kerberos principals
- Seeding OpenLDAP (OUs, users)
- Setting up `ldap.keytab`
- Configuring SASL & reloading services

### Manual Seeding Commands

```bash
make seed-ldap                # Seed test OUs and users in LDAP
make seed-kerberos            # Add kerberos test users
make seed-kerberos-keytab     # Generate & copy keytab for LDAP
make apply-authz-ldap         # Apply LDAP authz config
make configure-sasl           # Enable GSSAPI
```

---

## 🌱 Seeding the Database

```bash
make seed-dev     # Seed development database
make seed-prod    # Seed production database
```

---

## 🧦 Pre-commit & Linting

### One-time setup:

```bash
pre-commit install
```

### Run hooks manually:

```bash
make pre-commit-run
```

### Linting:

```bash
make lint       # Uses GolangCI-Lint
make fmt        # Formats with gci + goimports
```

---

## 🔐 Security

Run static and vulnerability scans:

```bash
make security-scan
```

Runs:

- `gosec`
- `govulncheck`

---

## 📚 Dependencies Overview

### Major Libraries

| Category        | Libraries Used                                                                |
| --------------- | ----------------------------------------------------------------------------- |
| Web Framework   | [Gin](https://github.com/gin-gonic/gin)                                       |
| ORM/Schema      | [Ent](https://entgo.io)                                                       |
| DB Migrations   | [Goose](https://github.com/pressly/goose)                                     |
| Auth            | Kerberos, OpenLDAP                                                            |
| Background Jobs | [robfig/cron](https://github.com/robfig/cron)                                 |
| Logging         | [zerolog](https://github.com/rs/zerolog)                                      |
| Redis           | [go-redis v9](https://github.com/redis/go-redis)                              |
| Validation      | [validator/v10](https://github.com/go-playground/validator)                   |
| Pre-commit      | [pre-commit](https://pre-commit.com/)                                         |
| Security        | [gosec](https://github.com/securego/gosec), [govulncheck](https://pkg.go.dev) |

---

## 📜 Environment Variables

Located in `configs/dev.env` and `configs/prod.env`. Includes:

- `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_HOST`, `DB_PORT`
- `MYSQL_ROOT_PASSWORD`
- Others used in runtime config

---

## 🗃️ Useful Commands Reference

| Command             | Purpose                                |
| ------------------- | -------------------------------------- |
| `make bootstrap`    | Install all dev tools                  |
| `make run-dev`      | Start with hot reload via Air          |
| `make help`         | Show all Makefile commands             |
| `make print-db-url` | Print DB connection string (for Goose) |
| `make clean`        | Clean build and cache                  |
| `make ent-generate` | Generate Ent code                      |
| `make ent-init`     | Create new Ent schema interactively    |

---

## 🧠 Pro Tip

Ensure `$GOPATH/bin` is in your `$PATH`:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

---
