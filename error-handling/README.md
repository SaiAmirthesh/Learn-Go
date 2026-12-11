# Error Handling in Depth

Notes and a simple practice problem covering **Error Handling in Depth** in Go.

Starter code is in [main.go](./main.go).

---

## 1. The `error` Interface

In Go, errors are ordinary values, not exceptions. Any type that implements the built-in `error` interface can be returned as an error:

```go
type error interface {
    Error() string
}
```

A function that can fail returns `error` as its last return value, and `nil` when it succeeds:

```go
result, err := doSomething()
if err != nil {
    return err
}
```

---

## 2. `errors.New()` vs. `fmt.Errorf()`

- **`errors.New(text)`** — creates a simple static error message:
  ```go
  err := errors.New("amount must be positive")
  ```
- **`fmt.Errorf(format, ...)`** — creates a formatted error message with dynamic values:
  ```go
  err := fmt.Errorf("invalid amount: %d", amount)
  ```

---

## 3. Sentinel Errors

A **sentinel error** is a package-level error variable representing a known failure condition:

```go
var (
    ErrInvalidAmount     = errors.New("invalid amount")
    ErrInsufficientFunds = errors.New("insufficient funds")
)
```

Callers can check which known error occurred using `errors.Is`.

---

## 4. Custom Error Types

When callers need extra structured details (like an error code, field name, or limit), define a struct that implements `Error() string`:

```go
type LimitError struct {
    Requested int
    MaxLimit  int
}

func (e *LimitError) Error() string {
    return fmt.Sprintf("requested %d exceeds daily limit of %d", e.Requested, e.MaxLimit)
}
```

---

## 5. Error Wrapping with `%w`

Use `%w` inside `fmt.Errorf` to add context while preserving the underlying error so callers can still inspect it:

```go
if amount <= 0 {
    return fmt.Errorf("withdraw failed: %w", ErrInvalidAmount)
}
```

> **Note:** Use `%w` when you want callers to inspect the underlying error. Use `%v` if you intentionally want to hide the original error type.

---

## 6. `errors.Is()` and `errors.As()`

Because wrapped errors contain extra context, comparing with `err == ErrInvalidAmount` will fail. Instead:

- **`errors.Is(err, target)`** — checks whether `target` (like a sentinel error) appears anywhere in the error chain:
  ```go
  if errors.Is(err, ErrInsufficientFunds) {
      fmt.Println("Please deposit more funds.")
  }
  ```

- **`errors.As(err, &target)`** — extracts a custom error type from the error chain so you can read its fields:
  ```go
  var limitErr *LimitError
  if errors.As(err, &limitErr) {
      fmt.Printf("Max allowed is %d (tried %d)\n", limitErr.MaxLimit, limitErr.Requested)
  }
  ```

---

## 7. Error-Handling Best Practices

1. **Handle errors immediately:** Check `if err != nil` right after the call and return early (keep the happy path unindented).
2. **Never silently ignore errors:** Avoid `_ = fn()` unless you intentionally do not care and document why.
3. **Add useful context when wrapping:** Prefix with what operation failed (e.g., `"load config: %w"`), not `"failed: %w"`.
4. **Lowercase, no trailing punctuation:** Error strings should start lowercase and avoid trailing periods because they are often wrapped together.
5. **Reserve `panic` for unrecoverable bugs:** Use `error` values for expected runtime failures like bad input, missing files, or network timeouts.

---

## 8. Practice Problem — Simple Bank Withdrawal

Build a small, easy-to-follow withdrawal checker in [main.go](./main.go).

### Tasks

1. **Sentinel errors:**
   - Define `ErrInvalidAmount = errors.New("amount must be greater than zero")` and `ErrInsufficientFunds = errors.New("insufficient funds")`.

2. **Custom error:**
   - Define `LimitError` with fields `Amount int` and `MaxLimit int`, and implement `Error() string`.

3. **Write `Withdraw(balance, amount, dailyLimit int) (int, error)`:**
   - If `amount <= 0`, return `0, fmt.Errorf("withdraw: %w", ErrInvalidAmount)`.
   - If `amount > dailyLimit`, return `0, &LimitError{Amount: amount, MaxLimit: dailyLimit}`.
   - If `amount > balance`, return `0, fmt.Errorf("withdraw %d from %d: %w", amount, balance, ErrInsufficientFunds)`.
   - Otherwise, return `balance - amount, nil`.

4. **In `main()`:**
   - Test `Withdraw` with 4 cases: valid (`200`), invalid (`-50`), over limit (`1500` when limit is `1000`), and insufficient funds (`900` when balance is `500`).
   - Print user-friendly messages using `errors.Is` for sentinel errors and `errors.As` for `*LimitError`.

### Running

```bash
go run ./error-handling/main.go
```
