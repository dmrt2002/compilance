# 🛠️ Makefile Command Reference

This project includes a comprehensive `Makefile` to streamline development, testing, Docker workflows, database migrations, security scanning, and more.

Use:

```bash
make help
```

to list all available commands.

---

## 📦 General Commands

| Command              | Description                                       |
|----------------------|---------------------------------------------------|
| `make help`          | Display all available make commands.              |
| `make build`         | Build the main server binary.                     |
| `make build-cron`    | Build the cron job binary.                        |
| `make build-worker`  | Build the background worker binary.               |
| `make run`           | Run the server without hot reload.               |
| `make run-dev`       | Run the server with hot reload using `air`.       |
| `make clean`         | Remove build artifacts and Go cache.              |
| `make test`          | Run all Go unit tests with verbose output.        |

---

## 🐘 Database: MySQL + Goose Migration Commands

| Command                    | Description                                         |
|----------------------------|-----------------------------------------------------|
| `make migration-create`    | Create a new migration file (prompted for name).    |
| `make migration-up`        | Apply all pending migrations.                       |
| `make migration-down`      | Rollback the last applied migration.                |
| `make migration-step-up`   | Prompt and step up N migrations.                    |
| `make migration-step-down` | Prompt and step down N migrations.                  |
| `make migration-status`    | Show current migration status.                      |
| `make migration-version`   | Print the current DB schema version.                |
| `make migration-up-to`     | Migrate up to a specific version.                   |
| `make migration-redo`      | Re-run the latest migration.                        |
| `make migration-reset`     | Roll down all migrations and reapply them.          |
| `make migration-fix`       | Fix sequential numbering of migration files.        |
| `make migration-validate`  | Validate migration files for syntax or issues.      |

---

## 🐳 Docker Compose Commands

### Development

| Command                         | Description                               |
|----------------------------------|-------------------------------------------|
| `make compose-up-dev`           | Start dev containers in the background.   |
| `make compose-down-dev`         | Stop dev containers.                      |
| `make compose-build-dev`        | Build dev Docker images.                  |
| `make compose-logs-server-dev`  | Tail logs from the dev server container.  |
| `make compose-logs-worker-dev`  | Tail logs from the dev worker container.  |
| `make compose-logs-cron-dev`    | Tail logs from the dev cron container.    |
| `make compose-logs-redis-dev`   | Tail logs from the dev Redis container.   |

### Production

| Command                          | Description                               |
|----------------------------------|-------------------------------------------|
| `make compose-up-prod`           | Start prod containers in the background.  |
| `make compose-down-prod`         | Stop prod containers.                     |
| `make compose-build-prod`        | Build prod Docker images.                 |
| `make compose-logs-server-prod`  | Tail logs from the prod server container. |
| `make compose-logs-worker-prod`  | Tail logs from the prod worker container. |
| `make compose-logs-cron-prod`    | Tail logs from the prod cron container.   |
| `make compose-logs-redis-prod`   | Tail logs from the prod Redis container.  |

---

## 🧱 Ent ORM Commands

| Command             | Description                                      |
|---------------------|--------------------------------------------------|
| `make ent-generate` | Generate Ent schema code from `ent/schema`.      |
| `make ent-init`     | Prompt for new Ent schema name and create it.    |

---

## 📦 Database Seeding & Backup

| Command             | Description                                              |
|---------------------|----------------------------------------------------------|
| `make seed`         | Run the Go seeder script to populate initial data.       |
| `make backup-db`    | Backup MySQL database to the `./backups` directory.      |
| `make restore-db`   | Restore the latest backup from `./backups`.              |

---

## 🔐 Kerberos + OpenLDAP Integration

| Command                        | Description                                                |
|--------------------------------|------------------------------------------------------------|
| `make seed-ldap`               | Seed LDAP with default users and organizational units.     |
| `make seed-kerberos`           | Create initial Kerberos principals (e.g., john, alice).    |
| `make seed-kerberos-keytab`    | Create keytab file for LDAP service principal.             |
| `make copy-ldap-keytab`        | Copy keytab from container to local `docker/` directory.   |
| `make restart-openldap`        | Restart OpenLDAP to apply keytab changes.                  |
| `make restart-server`          | Restart the main application server container.             |
| `make apply-authz-ldap`        | Apply LDAP authorization regex mappings.                   |
| `make configure-sasl`          | Configure SASL for GSSAPI in OpenLDAP container.           |
| `make kerberos-full-setup`     | Run full Kerberos + LDAP integration setup in order.       |

---

## 🧪 Linting & Formatting

| Command              | Description                                   |
|----------------------|-----------------------------------------------|
| `make lint`          | Run `golangci-lint` on the project codebase.  |
| `make fmt`           | Format code using `gci` and `goimports`.      |
| `make pre-commit-run`| Manually run all pre-commit hooks.            |

---

## 🔒 Security Scanning

| Command                | Description                                         |
|------------------------|-----------------------------------------------------|
| `make gosec-scan`      | Run static analysis using `gosec`.                 |
| `make govulncheck-scan`| Check dependency vulnerabilities using `govulncheck`. |
| `make security-scan`   | Run both `gosec` and `govulncheck`.                |

---

## ⚙️ Scaffolding

| Command               | Description                                                |
|-----------------------|------------------------------------------------------------|
| `make scaffold-module`| Prompt for module name and generate base service structure.|

---

## 🛠️ Setup

| Command          | Description                                                  |
|------------------|--------------------------------------------------------------|
| `make bootstrap` | Install development dependencies using the setup script.     |

---

### ✅ Tips

- Run `make bootstrap` after cloning the repo.
- Use `make run-dev` for local development with hot reload.
- Use `make seed-ldap` and `make seed-kerberos` for setting up local auth.
