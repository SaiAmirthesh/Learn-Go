# Go Internals

Notes covering Go's compilation pipeline, toolchain, runtime scheduler, memory management, garbage collection, and pointers.

---

## 1. How Go Works Internally

### Compilation Process

Go is a compiled language. Its source code is transformed into an executable program.

```
Go Source Code (.go)
        |
        v
Lexing and Parsing
        |
        v
Abstract Syntax Tree (AST)
        |
        v
Type Checking
        |
        v
Intermediate Representation (IR)
        |
        v
SSA Optimization
        |
        v
Machine Code Generation
        |
        v
Linking
        |
        v
Executable Binary
```

### Important Compilation Stages

1. **Lexing:** Converts source code into tokens.
2. **Parsing:** Checks syntax and builds an AST.
3. **Type checking:** Checks whether operations use compatible types.
4. **Intermediate representation:** Converts code into an internal representation.
5. **Optimization:** Optimizes code, including through SSA-based compiler passes.
6. **Code generation:** Produces machine code.
7. **Linking:** Combines compiled code and required dependencies.

### Go Toolchain Commands

Create a project:

```bash
mkdir go-learning
cd go-learning
go mod init go-learning
```

Run a program:

```bash
go run .
```

Build an executable:

```bash
go build
```

Build with a custom executable name:

```bash
go build -o app.exe
```

Check Go version:

```bash
go version
```

Format code:

```bash
go fmt ./...
```

### What is `go.mod`?

The `go.mod` file defines the Go module.

Example:

```go
module go-learning

go 1.24
```

It identifies the module and records its Go version and dependencies.

---

## 2. Go Runtime

The Go runtime is the collection of runtime components that support a running Go program. It is linked into Go executables and provides:

- Goroutine scheduling.
- Garbage collection.
- Memory allocation.
- Stack management.
- Synchronization support.
- Runtime support for channels and other language features.

### Goroutine Scheduler: G-M-P Model

Go uses a scheduler to manage goroutines, commonly described using three components:

| Component | Meaning |
| --- | --- |
| `G` | Goroutine: the unit of work. |
| `M` | Machine: an operating-system thread. |
| `P` | Processor: the resources required to execute Go code. |

Simplified model:

```
        Go Runtime
             |
       Scheduler
             |
       +-----+-----+
       |     P     |
       +-----+-----+
             |
       +-----+-----+
       |     M     |
       +-----+-----+
             |
         Goroutine
```

A `P` manages runnable goroutines and is associated with an `M` while executing Go code.

### `GOMAXPROCS`

`GOMAXPROCS` controls how many operating-system threads can execute Go code simultaneously.

```go
package main

import (
    "fmt"
    "runtime"
)

func main() {
    fmt.Println(runtime.GOMAXPROCS(0))
}
```

Passing `0` reports the current setting without changing it.

---

## 3. Memory Management in Go

Go manages memory automatically using a garbage collector. Two important memory concepts are the **stack** and the **heap**.

### Stack

The stack stores function call frames and local execution state.

- Fast allocation and cleanup.
- Associated with goroutine execution.
- Automatically grows when necessary.
- Function call frames are removed as calls return.

```go
func calculate() int {
    x := 10
    y := 20

    return x + y
}
```

### Heap

The heap stores dynamically allocated objects whose lifetimes may extend beyond a function call.

```go
func createValue() *int {
    x := 100
    return &x
}
```

Here, the returned pointer must remain valid after the function returns. The compiler's escape analysis determines that `x` must have a lifetime beyond the function call.

### Escape Analysis

Escape analysis determines whether values can safely remain in stack storage or need to be allocated on the heap.

Inspect escape analysis:

```bash
go build -gcflags="-m" .
```

> **Important:** Taking an address does not automatically mean a value must be allocated on the heap. The compiler decides based on how the value is used.

### Garbage Collection

Go uses a concurrent tracing garbage collector.

Basic process:

1. Identify objects that are still reachable.
2. Trace references from roots such as stacks and globals.
3. Mark reachable objects.
4. Reclaim unreachable objects.

The collector uses short stop-the-world phases as well as concurrent work. You normally do not manually free memory in Go.

---

## 4. Pointers

A pointer stores the memory address of another value.

### Pointer Declaration

```go
var x int = 10
var p *int = &x
```

- `x` is an integer.
- `&x` gives the address of `x`.
- `p` stores that address.
- `*p` accesses the value at that address.

```go
fmt.Println(x)
fmt.Println(p)
fmt.Println(*p)
```

### Address Operator (`&`)

```go
x := 100
p := &x

fmt.Println(p)
```

`&` gets the address of a variable.

### Dereferencing (`*`)

```go
x := 100
p := &x

*p = 200

fmt.Println(x) // 200
```

Changing the value through a pointer changes the original variable.

### Nil Pointers

```go
var p *int

fmt.Println(p) // nil
```

You cannot dereference a `nil` pointer:

```go
fmt.Println(*p) // Runtime panic
```

### Go Passes Arguments by Value

Go always passes arguments by value. When passing a pointer, Go copies the pointer value, which still points to the same underlying variable.

```go
func update(x *int) {
    *x = 100
}

func main() {
    number := 10

    update(&number)

    fmt.Println(number) // 100
}
```

### Common Pointer Mistakes

#### 1. Dereferencing an uninitialized pointer

Incorrect:

```go
var p *int
fmt.Println(*p)
```

Correct:

```go
var x int
p := &x
fmt.Println(*p)
```

#### 2. Using a pointer where a normal value is sufficient

Incorrect:

```go
var name *string
fmt.Scan(&name)
```

Correct:

```go
var name string
fmt.Scan(&name)
```

You do not need a pointer variable just to receive user input. `fmt.Scan` itself accepts pointers to values.
