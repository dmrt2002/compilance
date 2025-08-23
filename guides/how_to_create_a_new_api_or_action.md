
# 🏗️ How to Create a New Action

This guide explains how to create a new Action in a module and how it integrates with the rest of the system. It also clarifies when you need to re-run `wire` after adding new code.

---

## 📂 Directory Structure Recap

Each module is organized like this:

```
internal/<module>/
├── actions/                 # Contains action logic
├── registry/actions.go      # Action registry struct
├── routes/module_routes.go  # API bindings for actions
└── wire.go                  # Wire set for dependency injection
```

---

## 🧱 Step 1: Create the Action File

Create a new file in the `actions/` directory (e.g., `update_status.go`) with the following structure:

```go
package actions

type UpdateStatusAction struct {}

func NewUpdateStatusAction() *UpdateStatusAction {
    return &UpdateStatusAction{}
}

func (a *UpdateStatusAction) Run(ctx context.Context, input UpdateStatusInput) (UpdateStatusOutput, error) {
    // Business logic goes here
}

func (a *UpdateStatusAction) Handler() gin.HandlerFunc {
    return func(c *gin.Context) {
        var input UpdateStatusInput
        if err := c.ShouldBindJSON(&input); err != nil {
            c.JSON(http.StatusBadRequest, shareddto.NewErrorResponse(err))
            return
        }

        output, err := a.Run(c.Request.Context(), input)
        if err != nil {
            c.JSON(http.StatusInternalServerError, shareddto.NewErrorResponse(err))
            return
        }

        c.JSON(http.StatusOK, shareddto.NewSuccessResponse(output))
    }
}
```

✅ Use only typed structs for input/output.

---

## 🧩 Step 2: Add to Registry

In `registry/actions.go`, add your new action field:

```go
type <ModuleName>Actions struct {
    SayHello *actions.SayHelloAction
    UpdateStatus *actions.UpdateStatusAction
}
```

If you're manually writing a constructor (optional):

```go
func New<ModuleName>Actions(hello *actions.SayHelloAction, update *actions.UpdateStatusAction) *<ModuleName>Actions {
    return &<ModuleName>Actions{
        SayHello: hello,
        UpdateStatus: update,
    }
}
```

Or if you're using `wire.Struct(...)`, no change is needed in the constructor.

---

## 🧶 Step 3: Wire It

In `wire.go`, add the constructor to the Wire set:

```go
var <ModuleName>Set = wire.NewSet(
    actions.NewSayHelloAction,
    actions.NewUpdateStatusAction, // 🔧 Add this line
    wire.Struct(new(registry.<ModuleName>Actions), "*"),
)
```

---

## 🚦 Step 4: Bind the Route

In `routes/module_routes.go`, register the new route:

```go
group.POST("/update-status", actions.UpdateStatus.Handler())
```

Use `group.GET`, `POST`, etc., based on the endpoint type.

---

## 🔁 When to Re-run `wire`

You **must run** `wire` if:

- You added a **new constructor function** (e.g., `NewUpdateStatusAction`).
- You updated the `wire.NewSet(...)` with new providers.
- You changed the **registry struct** used by DI.

```bash
go run github.com/google/wire/cmd/wire
```

You **do not need to run** `wire` if:

- You only updated an existing `Run()` or `Handler()` method.
- You added new routes in `routes/` but didn’t touch `wire.go`.

---

## ✅ Done

Your new action is ready and wired into the system:

- Keep logic cleanly split: business in `Run()`, HTTP in `Handler()`.
- Use only typed structs and avoid dynamic types.
- Re-run `wire` only when wiring changes.

---
