
# 📘 Project Best Practices & Conventions

This document outlines essential guidelines, conventions, and best practices that keep the backend architecture clean, scalable, and easy to maintain.

---

## 🏗️ Action Pattern Principles

- Every API must be implemented as an Action.
- Each action consists of `Run(ctx, input)` and `Handler() gin.HandlerFunc`.
- Input/output must use **typed structs**. No use of `map[string]interface{}`.
- All response formatting must happen **only inside Handler()** using `shareddto.APIResponse`.

---

## 🔁 Dependency Injection with Wire

- Each module has its own `wire.go` with a `wire.NewSet(...)` declaration.
- Registries (e.g., `Customer360Actions`) collect actions and are wired via `wire.Struct(...)`.
- The root DI is declared in `internal/di/wire.go`, composing all module sets.
- Run `wire` only if:
  - You added or removed a constructor.
  - You added a new field to a registry struct.
  - You modified a module’s wire set.

---

## 🧩 Routing Rules

- Each module must define a `Register<ModuleName>Routes()` inside `routes/module_routes.go`.
- Use the route group convention:

```go
group := router.Group("/<moduleName>")
group.Use(authMiddleware.Auth())
group.POST("/something", actions.SomeAction.Handler())
```

- API route files should only use `Handler()` and **not contain business logic**.

---

## 🧼 Naming Conventions

| Entity         | Convention                |
|----------------|---------------------------|
| Action files   | `snake_case.go`           |
| Action structs | `PascalCaseAction`        |
| DTO structs    | `PascalCase + Input/Output` |
| Routes files   | `module_routes.go`        |
| Wire sets      | `<ModuleName>Set`         |
| Registries     | `<ModuleName>Actions`     |
| Middleware     | `authMiddleware.Auth()`   |

---

## 🧪 Module Design Rules

- Keep modules **self-contained and isolated**.
- Each module can depend on:
  - Shared middleware/util packages.
  - Its own DTOs and actions.
- Avoid cross-module imports (e.g., customer360 importing from term_deposit). Use interface abstraction if needed.

---

## ⚠️ What to Avoid

- ❌ Putting logic in routes or handlers.
- ❌ Using dynamic types (`interface{}`, `map[string]interface{}`) in business logic.
- ❌ Skipping DI — always wire everything via `wire.go`.
- ❌ Mutating shared state inside actions.

---

## ✅ Checklist Before Committing

- [ ] New actions follow the `Run()` + `Handler()` split.
- [ ] Wire file includes all constructors.
- [ ] `AppDependencies` is updated correctly.
- [ ] Routes are registered using registry and grouped with middleware.
- [ ] Action input/output are strongly typed.
- [ ] Error handling uses standard sentinel errors or shared error types.

---

This guide helps maintain consistent architecture and scalable practices across all modules.

