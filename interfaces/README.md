# Interfaces in Depth

Notes and a simple practice problem covering **Interfaces in Depth** in Go.

Starter code is in [main.go](./main.go).

---

## 1. Interface Internals

Conceptually, an interface value in Go is a two-word pair holding:

```
Interface Value
+--------------------+--------------------+
| Concrete Type      | Concrete Value     |
| (e.g. *Card)       | (pointer / data)   |
+--------------------+--------------------+
```

- When an interface variable is uninitialized, **both** its type and value are `nil` — only then is `iface == nil` true.
- An interface value is **non-nil** whenever it holds a concrete type, even if the concrete value inside is a `nil` pointer (see Section 6).

---

## 2. Implicit Implementation

Go does **not** use an `implements` keyword. A type satisfies an interface automatically as soon as it defines all the methods required by that interface:

```go
type Payer interface {
    Pay(amount int) string
}

type Cash struct{}

func (c Cash) Pay(amount int) string {
    return fmt.Sprintf("Paid %d in cash", amount)
}
```

`Cash` satisfies `Payer` implicitly. This decouples packages: a new interface can be satisfied by types you did not even write.

---

## 3. Interface Composition

Small interfaces can be embedded inside larger interfaces, just like struct embedding:

```go
type Payer interface {
    Pay(amount int) string
}

type Refundable interface {
    Refund(amount int) string
}

// PaymentProcessor composes both interfaces.
type PaymentProcessor interface {
    Payer
    Refundable
}
```

Any type that implements both `Pay` and `Refund` automatically implements `PaymentProcessor`. (In the standard library, `io.ReadWriter` is composed of `io.Reader` and `io.Writer`.)

---

## 4. Empty Interface (`any`)

`any` is a built-in alias for `interface{}` (an interface with zero methods). Because every type has at least zero methods, every value satisfies `any`:

```go
func PrintValue(v any) {
    fmt.Println(v)
}
```

Use `any` sparingly (e.g., formatting, JSON decoding, logging) because you give up compile-time type checking until you inspect the value at runtime.

---

## 5. Type Assertions and Type Switches

### Type Assertion

Extract the underlying concrete value from an interface using the comma-ok pattern (safe, never panics):

```go
var v any = "hello"

s, ok := v.(string)
if ok {
    fmt.Println("String length:", len(s))
}
```

> **Warning:** `s := v.(string)` without `, ok` will panic at runtime if `v` does not hold a `string`.

### Type Switch

Handle multiple possible concrete types cleanly:

```go
func Describe(v any) {
    switch val := v.(type) {
    case int:
        fmt.Println("Integer:", val)
    case string:
        fmt.Println("String:", val)
    case Payer:
        fmt.Println("Payer:", val.Pay(100))
    default:
        fmt.Printf("Unknown type: %T\n", val)
    }
}
```

---

## 6. Nil Interfaces vs. Typed Nil Values

This is one of Go's most famous gotchas:

```go
type Card struct {
    Last4 string
}

func (c *Card) Pay(amount int) string {
    return fmt.Sprintf("Paid %d with card %s", amount, c.Last4)
}

func main() {
    var p Payer          // nil interface: (type=nil, value=nil)
    fmt.Println(p == nil) // true

    var c *Card = nil    // typed nil pointer
    p = c                // interface now holds (type=*Card, value=nil)
    fmt.Println(p == nil) // FALSE!
}
```

**Why is `p == nil` false?** Because `p` knows its concrete type is `*Card`, even though the pointer value is `nil`.

**Takeaway:** When returning an `error` (which is an interface), return an explicit `nil` on success — never a typed `nil` pointer like `var err *MyError = nil; return err`.

---

## 7. Interface Design Principles

1. **Keep interfaces small:** 1–3 methods is ideal (`io.Reader`, `io.Writer`, `fmt.Stringer`). Smaller interfaces are easier to implement and test.
2. **Define interfaces on the consumer side:** Define the interface in the package that *uses* it, not in the package that implements it.
3. **Accept interfaces, return structs:** Functions should accept interfaces for flexibility, while constructors should return concrete structs so callers have full access to fields and methods.

---

## 8. Practice Problem — Simple Payment Methods

Build a small payment checkout example in [main.go](./main.go).

### Tasks

1. **Define small interfaces and compose them:**
   - `Payer` with `Pay(amount int) string`
   - `Refundable` with `Refund(amount int) string`
   - `PaymentProcessor` composing `Payer` and `Refundable`

2. **Implement concrete types:**
   - `Cash` (implements `Payer` only)
   - `Card` with `Holder string` (implements both `Pay` and `Refund`, so it satisfies `PaymentProcessor`)

3. **Write helper functions:**
   - `Checkout(p Payer, amount int)` — prints `p.Pay(amount)`
   - `ProcessRefund(r Refundable, amount int)` — prints `r.Refund(amount)`
   - `Inspect(v any)` — uses a **type switch** to handle `int`, `string`, `Payer`, and `default`

4. **In `main()`:**
   - Pass both `Cash` and `Card` into `Checkout`.
   - Pass `Card` into `ProcessRefund` (and verify `Card` can be assigned to `PaymentProcessor`).
   - Test `Inspect` with an `int`, a `string`, and a `Card`.
   - Briefly test the **nil interface vs. typed nil** check (`var p Payer = (*Card)(nil)` vs `var p Payer`).

### Running

```bash
go run ./interfaces/main.go
```
