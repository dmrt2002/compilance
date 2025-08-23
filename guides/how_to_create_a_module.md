
# 📦 How to Add a New Module

This guide explains how to add a new module using the `scaffold-module` generator. The generator creates a boilerplate module with an example action (`SayHelloAction`) and fully wired structure. Developers can use this as a base to add more actions and logic.

---

## ⚙️ Step 1: Run Scaffold Command

```bash
make scaffold-module MODULE=<moduleName>
```

This generates:

```bash
/internal/<moduleName>/
├── actions/
│   └── say_hello.go             # SayHelloAction with Handler and Run
├── registry/
│   └── actions.go               # TestmoduleActions struct
├── routes/
│   └── module_routes.go         # Register<Module>Routes function
└── wire.go                      # wire.NewSet for the module
```

✅ This includes a working example action and full wiring boilerplate.

---

## 🛠️ Step 2: Review Action

In `actions/say_hello.go`:

```go
type SayHelloAction struct {}

func NewSayHelloAction() *SayHelloAction {
    return &SayHelloAction{}
}

func (a *SayHelloAction) Run(ctx context.Context, input SayHelloInput) (SayHelloOutput, error) {
    return SayHelloOutput{Message: "Hello, " + input.Name}, nil
}

func (a *SayHelloAction) Handler() gin.HandlerFunc {
    return func(c *gin.Context) {
        var input SayHelloInput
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

---

## 🔗 Step 3: Registry (Generated)

`registry/actions.go`:

```go
package registry

import "github.com/ZethicTech/bank-backend-base/internal/testmodule/actions"

type TestmoduleActions struct {
    SayHello *actions.SayHelloAction
}
```

---

## 🧶 Step 4: Wire Set (Generated)

`wire.go`:

```go
//go:build wireinject
// +build wireinject

package testmodule

import (
    "github.com/ZethicTech/bank-backend-base/internal/testmodule/actions"
    "github.com/ZethicTech/bank-backend-base/internal/testmodule/registry"
    "github.com/google/wire"
)

var TestmoduleSet = wire.NewSet(
    actions.NewSayHelloAction,
    wire.Struct(new(registry.TestmoduleActions), "*"),
)
```

---

## 🚦 Step 5: Register Routes

`routes/module_routes.go`:

```go
package routes

import (
    "github.com/ZethicTech/bank-backend-base/internal/testmodule/registry"
    "github.com/gin-gonic/gin"
)

func RegisterTestmoduleRoutes(router *gin.RouterGroup, actions *registry.TestmoduleActions) {
    group := router.Group("/testmodule")
    group.GET("/say-hello", actions.SayHello.Handler())
}
```

---

## 🔧 Step 6: Integrate in DI (`internal/di/wire.go`)

Import and wire the module:

```go
import testmodule "github.com/ZethicTech/bank-backend-base/internal/testmodule"
testmoduleregistry "github.com/ZethicTech/bank-backend-base/internal/testmodule/registry"
```

```go
wire.Build(
    ...,
    testmodule.TestmoduleSet,
)
```

Add to `AppDependencies`:

```go
type AppDependencies struct {
    ...
    TestmoduleActions *testmoduleregistry.TestmoduleActions
}
```

---

## 🌐 Step 7: Register in Router

In `internal/router/api_v1.go`:

```go
import testmoduleRoutes "github.com/ZethicTech/bank-backend-base/internal/testmodule/routes"

func RegisterRoutes(router *gin.Engine, app *di.AppDependencies) {
    api := router.Group("/api/v1")
    ...
    testmoduleRoutes.RegisterTestmoduleRoutes(api, app.TestmoduleActions)
}
```

---

## ✅ Done!

You now have:

- A working example module `testmodule`
- `SayHelloAction` implemented and routed
- Fully wired DI + routing structure

Add more actions by copying the pattern.

---
