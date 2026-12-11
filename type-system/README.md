# Go's Type System

Notes and practice exercise covering **Module 3: Go's Type System** — methods, value vs. pointer receivers, interfaces, composition & embedding, generics, and idiomatic error handling.

Starter code for the practice problem is in [main.go](./main.go).

---

## 1. Methods

A **method** is a function with a special **receiver** argument placed between `func` and the method name. Methods attach behavior to a type (usually a `struct`, though any defined type in the same package can have methods).

```go
package main

import "fmt"

type Device struct {
    ID        int
    Name      string
    IPAddress string
    Port      int
    Connected bool
}

// Value receiver: reads Device without modifying the caller's copy
func (d Device) Summary() string {
    return fmt.Sprintf("[%d] %s (%s:%d) connected=%t", d.ID, d.Name, d.IPAddress, d.Port, d.Connected)
}

func main() {
    d := Device{ID: 101, Name: "Laptop", IPAddress: "192.168.1.10", Port: 8080, Connected: true}
    fmt.Println(d.Summary())
}
```

### Value Receivers vs. Pointer Receivers

Because Go passes everything by value, a **value receiver** `(d Device)` receives a copy of the struct. Changes made inside the method do **not** affect the original variable.

A **pointer receiver** `(d *Device)` receives the memory address of the struct, so it can mutate the caller's struct and avoids copying large structs.

```go
// Pointer receiver: mutates the original Device
func (d *Device) Connect() {
    d.Connected = true
}

func (d *Device) Disconnect() {
    d.Connected = false
}
```

Usage:

```go
d := Device{ID: 101, Name: "Laptop"}
d.Connect() // Go automatically takes (&d).Connect()
fmt.Println(d.Connected) // true
```

### When to Use Each

| Receiver Type | Behavior | When to Use |
| --- | --- | --- |
| Value `(d Device)` | Operates on a copy | Read-only methods, small immutable value types |
| Pointer `(d *Device)` | Operates on the original value | Method needs to mutate fields, struct is large, or consistency across methods on the same type |

> **Rule of thumb:** If any method on a type needs a pointer receiver, prefer pointer receivers for all methods on that type so its method set stays consistent.

---

## 2. Interfaces

An **interface** defines a set of method signatures (behavior). Unlike Java or C#, Go interfaces are satisfied **implicitly** — there is no `implements` keyword.

If a type implements every method declared by an interface, it satisfies that interface automatically.

```go
type Endpoint interface {
    Address() string
}

func (d Device) Address() string {
    return fmt.Sprintf("%s:%d", d.IPAddress, d.Port)
}

func Ping(e Endpoint) {
    fmt.Println("Pinging", e.Address())
}
```

Any type with an `Address() string` method can be passed to `Ping`.

### Standard Library Examples

- `fmt.Stringer`:
  ```go
  type Stringer interface {
      String() string
  }
  ```
  Implementing `String() string` controls how `fmt.Println` prints your type.
- `error`:
  ```go
  type error interface {
      Error() string
  }
  ```

### Value vs. Pointer Receivers and Interface Satisfaction

This is a key rule in Go's type system:

- A **value** `T` only includes methods with **value receivers** in its method set.
- A **pointer** `*T` includes methods with **both value and pointer receivers** in its method set.

```go
type Toggleable interface {
    Connect()
}

func (d *Device) Connect() {
    d.Connected = true
}

var t Toggleable
// t = Device{}   // Compile error: Device does not implement Toggleable (Connect has pointer receiver)
t = &Device{}     // Works: *Device has Connect() in its method set
```

### Empty Interface (`any`), Type Assertions, and Type Switches

`any` is an alias for `interface{}` and can hold a value of any type. Inspect its concrete type safely using the "comma-ok" type assertion or a `switch`:

```go
func describe(v any) {
    switch val := v.(type) {
    case Device:
        fmt.Println("Device:", val.Name)
    case string:
        fmt.Println("String:", val)
    default:
        fmt.Printf("Other type: %T\n", val)
    }
}
```

Single type assertion:

```go
dev, ok := v.(Device)
if ok {
    fmt.Println(dev.Name)
}
```

> **Tip:** Prefer small, focused interfaces (1–3 methods) defined near the consumer rather than large interfaces.

---

## 3. Composition and Struct Embedding

Go does not have class inheritance. Instead, it favors **composition** — building complex types out of smaller types.

When you embed a struct without giving it a field name, its fields and methods are **promoted** to the outer struct.

```go
type Metadata struct {
    ID   int
    Name string
}

func (m Metadata) Label() string {
    return fmt.Sprintf("%s#%d", m.Name, m.ID)
}

type Node struct {
    Metadata  // Embedded struct
    IPAddress string
    Port      int
}
```

Now `Node` can access `ID`, `Name`, and `Label()` directly:

```go
n := Node{
    Metadata:  Metadata{ID: 1, Name: "Relay"},
    IPAddress: "10.0.0.1",
    Port:      9000,
}

fmt.Println(n.Name)    // Promoted field -> "Relay"
fmt.Println(n.Label()) // Promoted method -> "Relay#1"
```

### Method Shadowing & Interface Satisfaction

If `Node` defines its own `Label()` method, it shadows `Metadata.Label()`, while `n.Metadata.Label()` remains accessible. Also, because `Metadata`'s methods are promoted, `Node` automatically satisfies any interface that `Metadata` satisfies.

> **Composition vs. Inheritance:** Embedding is **not** subtyping — a `Node` cannot be passed to a function expecting a `Metadata` parameter (`func f(m Metadata)`). Use interfaces when you need polymorphism.

---

## 4. Generics

Generics (introduced in Go 1.18) let you write functions and data structures that work across multiple types while keeping compile-time type safety.

### Generic Functions

Type parameters go in square brackets `[T Constraint]` before the function parameters:

```go
// Filter returns elements from items for which keep returns true.
func Filter[T any](items []T, keep func(T) bool) []T {
    var result []T
    for _, item := range items {
        if keep(item) {
            result = append(result, item)
        }
    }
    return result
}
```

Usage:

```go
connected := Filter(devices, func(d Device) bool {
    return d.Connected
})
```

### Type Constraints

| Constraint | Meaning |
| --- | --- |
| `any` | Any type (alias for `interface{}`) |
| `comparable` | Any type that supports `==` and `!=` (useful for map keys and equality checks) |
| Custom union | e.g. `type Number interface { ~int \| ~float64 }` (`~` matches underlying types too) |

### Generic Types

You can also parameterize structs:

```go
type Registry[K comparable, V any] struct {
    items map[K]V
}

func NewRegistry[K comparable, V any]() *Registry[K, V] {
    return &Registry[K, V]{items: make(map[K]V)}
}

func (r *Registry[K, V]) Set(key K, val V) {
    r.items[key] = val
}

func (r *Registry[K, V]) Get(key K) (V, bool) {
    val, ok := r.items[key]
    return val, ok
}
```

---

## 5. Error Handling

Go treats errors as explicit return values rather than exceptions. Functions that can fail return `error` as their last return value.

### Returning and Checking Errors

```go
import (
    "errors"
    "fmt"
)

func ValidatePort(port int) error {
    if port < 1 || port > 65535 {
        return fmt.Errorf("invalid port %d: must be between 1 and 65535", port)
    }
    return nil
}
```

Callers check `err != nil` immediately:

```go
if err := ValidatePort(70000); err != nil {
    fmt.Println("Error:", err)
    return
}
```

### Sentinel Errors and `errors.Is`

Define reusable sentinel errors with `errors.New` and wrap context using `%w` in `fmt.Errorf`:

```go
var ErrDeviceNotFound = errors.New("device not found")

func FindDevice(devices map[int]Device, id int) (Device, error) {
    d, ok := devices[id]
    if !ok {
        return Device{}, fmt.Errorf("lookup id %d: %w", id, ErrDeviceNotFound)
    }
    return d, nil
}
```

Inspect wrapped errors with `errors.Is` (never `==` on wrapped errors):

```go
_, err := FindDevice(devices, 999)
if errors.Is(err, ErrDeviceNotFound) {
    fmt.Println("Handle missing device:", err)
}
```

### Custom Error Types and `errors.As`

When callers need structured details from an error, implement the `error` interface on a struct:

```go
type ConnectionError struct {
    DeviceName string
    Port       int
    Reason     string
}

func (e *ConnectionError) Error() string {
    return fmt.Sprintf("device %s (port %d): %s", e.DeviceName, e.Port, e.Reason)
}
```

Extract it from a wrapped error chain with `errors.As`:

```go
var connErr *ConnectionError
if errors.As(err, &connErr) {
    fmt.Println("Failed device:", connErr.DeviceName, "on port", connErr.Port)
}
```

---

## 6. Practice Problem — Multi-Channel Job Dispatcher

Build a type-safe background job dispatcher in [main.go](./main.go) that combines embedding, pointer/value receivers, interfaces, generics, and idiomatic error handling.

### Requirements

1. **Composition & Embedding**
   - Define a `BaseJob` struct with `ID int`, `Owner string`, `Attempts int`, and `Completed bool`.
   - Give `BaseJob` a value-receiver method `Info() string` (e.g., `"[ID] owner=Owner attempts=Attempts completed=Completed"`) and a pointer-receiver method `MarkDone()` that sets `Completed = true` and increments `Attempts`.
   - Define two job structs that **embed** `BaseJob`:
     - `EmailJob` (adds `Recipient string`, `Subject string`)
     - `WebhookJob` (adds `URL string`, `Retries int`)

2. **Custom & Sentinel Errors**
   - Define a sentinel error `ErrJobNotFound = errors.New("job not found")`.
   - Define a custom error struct `JobError` with `JobID int` and `Reason string`, implementing `Error() string`.

3. **Methods & Interfaces (Polymorphism)**
   - Define an `Executable` interface:
     ```go
     type Executable interface {
         fmt.Stringer
         Execute() error
     }
     ```
   - Implement `String() string` (value receiver) and `Execute() error` (**pointer receiver**) on both `EmailJob` and `WebhookJob`:
     - `EmailJob.Execute()` returns `*JobError` if `Recipient == ""`; otherwise prints sending details, calls `MarkDone()`, and returns `nil`.
     - `WebhookJob.Execute()` returns `*JobError` if `URL == ""` or `Retries < 0`; otherwise prints request details, calls `MarkDone()`, and returns `nil`.
   - Write `RunAll(jobs []Executable)` to execute each job polymorphically, inspecting failures with `errors.As` for `*JobError`.


5. **In `main()`**
   - Create at least 3 jobs (mix of `*EmailJob` and `*WebhookJob`, including one invalid job such as an empty `Recipient` or negative `Retries`).
   - Run all jobs via `RunAll`, verifying that pointer receivers allow `Execute()` to mutate `Attempts` and `Completed` on the underlying structs.
   - Store the jobs in `Store[int, Executable]`, test looking up a valid ID and a missing ID (`999`), and check `errors.Is(err, ErrJobNotFound)`.
   - Use `Filter` to collect and print only the jobs that completed successfully.

### Running

```bash
go run ./type-system/main.go
```
