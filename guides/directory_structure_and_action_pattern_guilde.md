
# 🔌 Dependency Injection Wiring Guide

This document explains how **Google Wire** is used to compose and inject dependencies across all modules into the central `AppDependencies` struct.

---

## 📁 Directory Structure

```bash
/internal
├── <module>/
│   ├── actions/             # All business logic
│   ├── registry/
│   │   └── actions.go       # Registry for action instances
│   ├── routes/
│   │   └── module_routes.go # Registers routes for this module
│   └── wire.go              # Wire Set for this module
├── di/
│   └── wire.go              # Root injector for AppDependencies
├── router/
│   ├── api_v1.go            # RegisterRoutes()
│   └── router.go            # SetupRouter()
main.go                      # App entry point
```

---

## 🧱 Module-Level Wiring

Each module defines a `wire.NewSet(...)` in its `wire.go` file, which includes:

- Constructors for all actions
- Any internal dependencies or services
- Registry constructor

```go
// internal/customer360/wire.go
var Customer360Set = wire.NewSet(
    actions.NewGetCustomerAction,
    actions.NewUpdateCustomerAction,
    registry.NewCustomer360Actions, // returns *Customer360Actions
)
```

---

## 🧩 Module Registry

Each module defines a registry struct to hold all actions:

```go
type Customer360Actions struct {
    GetCustomer    *actions.GetCustomerAction
    UpdateCustomer *actions.UpdateCustomerAction
}

func NewCustomer360Actions(get *actions.GetCustomerAction, update *actions.GetCustomerAction) *Customer360Actions {
    return &Customer360Actions{
        GetCustomer:    get,
        UpdateCustomer: update,
    }
}
```

This registry is injected into the router for that module.

---

## 🔗 Root DI Wiring (`internal/di/wire.go`)

The `AppSet` combines:

- Shared dependencies
- All module-level Wire sets
- The final `AppDependencies` constructor

```go
var AppSet = wire.NewSet(
    NewAppDependencies,

    // Shared deps
    NewEntClient,
    NewLogger,
    NewAuthMiddleware,

    // Module Wire sets
    authwire.AuthSet,
    customer360wire.Customer360Set,
    termdepositwire.TermDepositSet,
)
```

```go
type AppDependencies struct {
    EntClient          *ent.Client
    Logger             *zerolog.Logger
    AuthMiddleware     *middlewares.AuthMiddleware

    AuthActions        *registry.AuthActions
    Customer360Actions *registry.Customer360Actions
    TermDepositActions *registry.TermDepositActions
}
```

Final injector:

```go
func InitializeApp() (*AppDependencies, error) {
    wire.Build(AppSet)
    return &AppDependencies{}, nil
}
```

---

## 🚀 Application Bootstrap (`main.go`)

```go
func main() {
    app, err := di.InitializeApp()
    if err != nil {
        log.Fatal(err)
    }

    router := router.SetupRouter(app)
    router.Run(":8080")
}
```

---

## 🛣️ Route Registration

Router setup is clean and declarative:

```go
// internal/router/router.go
func SetupRouter(app *di.AppDependencies) *gin.Engine {
    router := gin.New()
    SetupMiddlewares(router)
    RegisterRoutes(router, app)
    return router
}
```

```go
// internal/router/api_v1.go
func RegisterRoutes(router *gin.Engine, app *di.AppDependencies) {
    api := router.Group("/api/v1")

    customer360routes.RegisterCustomer360Routes(api, app.Customer360Actions, app.AuthMiddleware)
    authroutes.RegisterAuthRoutes(api, app.AuthActions)
}
```

---

## ✅ Summary

- Each module is self-contained and follows a consistent pattern.
- Google Wire assembles all module dependencies into a unified `AppDependencies` struct.
- `main.go` initializes the app via `InitializeApp()`.
- The router layer consumes only registries and middleware, ensuring separation of concerns.
- No dynamic injection or `map[string]interface{}`—only strongly typed input/output across layers.

---
