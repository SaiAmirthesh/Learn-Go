# Packages and Modules

Notes and a simple multi-package practice exercise covering **Packages and Modules** in Go.

Starter files:
- Module file: [go.mod](./go.mod)
- Entry point: [main.go](./main.go)
- Custom package: [mathutil/mathutil.go](./mathutil/mathutil.go)

---

## 1. Package Fundamentals

A **package** is a directory containing `.go` files that belong together. Every `.go` file starts with a `package` declaration:

```go
package mathutil
```

- All `.go` files in the **same folder** must declare the **same** package name.
- Files in the same package share functions, types, variables, and constants directly (no import needed between files in the same folder).
- Organizing code into packages keeps responsibilities clear and reusable.

---

## 2. `package main` vs. Custom Packages

| Package Type | Purpose | Can Be Run Directly? |
| --- | --- | --- |
| `package main` | Executable entry point (must define `func main()`) | Yes (`go run .`, `go build`) |
| Custom package (e.g., `package mathutil`, `package greet`) | Reusable library imported by other packages | No — imported by `main` or tests |

---

## 3. Importing Packages

Use `import` to bring in standard library packages or local/third-party packages:

```go
import (
    "fmt"
    "strings"

    "packages-demo/mathutil" // local package inside this module
)
```

- **Standard library:** imported by short name (`"fmt"`, `"errors"`, `"os"`).
- **Local package:** imported using `<module-name>/<folder-path>` from `go.mod`.
- **Import alias:** useful if two packages share the same name:
  ```go
  import mu "packages-demo/mathutil"
  ```
- Unused imports cause a compile error in Go.

---

## 4. Exported vs. Unexported Identifiers

Go controls visibility using the **first letter** of an identifier (no `public` or `private` keywords):

| First Letter | Visibility | Example |
| --- | --- | --- |
| **Uppercase** | **Exported** (visible to other packages) | `Add`, `MaxLimit`, `User`, `User.Name` |
| **Lowercase** | **Unexported** (visible only inside the same package) | `helper`, `secretKey`, `user`, `User.age` |

```go
package mathutil

const DefaultFactor = 2 // Exported: accessible via mathutil.DefaultFactor
const internalSeed = 7  // Unexported: only usable inside package mathutil

func Add(a, b int) int { // Exported
    return a + b
}

func double(x int) int { // Unexported helper
    return x * DefaultFactor
}
```

> **Important:** Struct fields follow the exact same rule. If a field starts with a lowercase letter, other packages cannot read or write it directly.

---

## 5. Creating Multi-Package Projects

A clean multi-package Go project looks like this:

```
packages/
├── go.mod
├── main.go               (package main)
└── mathutil/
    └── mathutil.go       (package mathutil)
```

In `main.go`, import `"packages-demo/mathutil"` and call `mathutil.Add(2, 3)`.

---

## 6. Understanding `go.mod` and Modules

A **module** is a collection of Go packages versioned together, defined by a `go.mod` file at the module root.

```go
module packages-demo

go 1.24
```

Key commands:

| Command | Purpose |
| --- | --- |
| `go mod init <name>` | Creates a new `go.mod` file |
| `go mod tidy` | Adds missing dependencies and removes unused ones |
| `go run .` | Compiles and runs the `main` package in the current directory |
| `go build ./...` | Compiles all packages in the module |

---

## 7. Practice Problem — Simple Utility Package

Extend the starter multi-package project in `packages/` with small, reusable functions and structs.

### Tasks

1. **In [mathutil/mathutil.go](./mathutil/mathutil.go):**
   - Keep/use the exported `Add(a, b int) int` and unexported `clampPositive(n int) int` helper.
   - Add an exported function `Multiply(a, b int) int`.
   - Add an exported struct `Counter` with an exported field `Name string` and an unexported field `value int`, plus exported methods `Increment()` and `Value() int`.

2. **Create a second package `packages/greet/greet.go` (`package greet`):**
   - Add an exported function `Hello(name string) string` that returns `"Hello, <name>!"`.
   - Add an unexported helper `formatName(name string) string` (for example, trimming spaces or handling an empty name as `"Guest"`).

3. **In [main.go](./main.go):**
   - Import both `"packages-demo/mathutil"` and `"packages-demo/greet"`.
   - Call `mathutil.Add`, `mathutil.Multiply`, `Counter.Increment()`, and `greet.Hello`.
   - Confirm that trying to access an unexported identifier (like `mathutil.clampPositive` or `counter.value`) from `main` fails to compile.

### Running

Run from inside the `packages/` folder:

```bash
cd packages
go run .
```
