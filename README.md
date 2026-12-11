# Go Programming

Structured notes and practice code for learning Go — from internal runtime mechanics and language fundamentals to packages, error handling, interfaces, concurrency, standard library packages, and networking.

---

## Learning Roadmap

1. **Go Internals** *(Completed)*
   Compiler, execution pipeline, stack, heap, pointers, escape analysis, garbage collection, runtime.
   - Notes: [`internals/README.md`](./internals/README.md)

2. **Go Language Fundamentals** *(Completed)*
   Variables, constants, types, operators, control flow, functions, arrays, slices, maps, structs.
   - Fundamentals (intro, variables, types, operators, control flow, functions, user input): [`fundamentals/README.md`](./fundamentals/README.md) | [`fundamentals/main.go`](./fundamentals/main.go)
   - Arrays, Slices, and Maps: [`arrays/README.md`](./arrays/README.md) | [`arrays/main.go`](./arrays/main.go)
   - Structs: [`structs/README.md`](./structs/README.md) | [`structs/main.go`](./structs/main.go)

3. **Go's Type System** *(Completed)*
   Methods, value vs. pointer receivers, interfaces, composition, embedding, basic error handling.
   - Notes & Practice: [`type-system/README.md`](./type-system/README.md) | [`type-system/main.go`](./type-system/main.go)

4. **Packages and Modules** *(Next / Current module)*
   Package fundamentals, `package main` vs custom packages, imports, exported vs unexported identifiers, multi-package projects, `go.mod`.
   - Notes & Practice: [`packages/README.md`](./packages/README.md) | [`packages/main.go`](./packages/main.go)

5. **Error Handling in Depth**
   `error` interface, sentinel errors, custom error types, `errors.New()`, `fmt.Errorf()`, wrapping (`%w`), `errors.Is()`, `errors.As()`, best practices.
   - Notes & Practice: [`error-handling/README.md`](./error-handling/README.md) | [`error-handling/main.go`](./error-handling/main.go)

6. **Interfaces in Depth**
   Interface internals, implicit implementation, composition, `any`, type assertions, type switches, nil interfaces vs typed nil, design principles.
   - Notes & Practice: [`interfaces/README.md`](./interfaces/README.md) | [`interfaces/main.go`](./interfaces/main.go)

7. **Go Concurrency**
   Processes vs threads vs goroutines, G-M-P scheduler, channels (buffered/unbuffered, directions), `select`, `sync.WaitGroup`, `Mutex`/`RWMutex`, race detector, `context`, worker pools, concurrent networking.
   - Notes & Practice: [`concurrency/README.md`](./concurrency/README.md) | [`concurrency/main.go`](./concurrency/main.go)

8. **Go Standard Library**
   `fmt`, `os`, `io`, `bufio`, `sync`, `context`, `encoding/json`, `net`, `net/http`, `crypto`.

9. **Networking with Go**
   TCP, UDP, sockets, HTTP, WebSockets, connection handling, encryption and protocols.

---

## Repository Structure

| Folder | Module | Contents |
| --- | --- | --- |
| [`internals/`](./internals/README.md) | 1. Go Internals | Compilation pipeline, `go.mod` & toolchain, G-M-P scheduler, `GOMAXPROCS`, stack vs heap, escape analysis, GC, pointers |
| [`fundamentals/`](./fundamentals/README.md) | 2. Go Language Fundamentals | Introduction to Go, variables, constants, data types, operators, conditionals, loops, functions, user input, beginner practice code |
| [`arrays/`](./arrays/README.md) | 2. Go Language Fundamentals | Arrays, slices (`make`, `append`, `copy`, internals), maps (device registry, concurrency notes), comparisons, practice code |
| [`structs/`](./structs/README.md) | 2. Go Language Fundamentals | Struct definitions, zero values, literals, value semantics, slices & maps of structs (`Device`, `Student`) |
| [`type-system/`](./type-system/README.md) | 3. Go's Type System | Methods, value vs pointer receivers, interfaces, composition & embedding, Job Execution System practice |
| [`packages/`](./packages/README.md) | 4. Packages and Modules | Custom packages, exported vs unexported identifiers, imports, multi-package layout, `go.mod` |
| [`error-handling/`](./error-handling/README.md) | 5. Error Handling in Depth | `error` interface, sentinel & custom errors, `%w` wrapping, `errors.Is`, `errors.As`, best practices |
| [`interfaces/`](./interfaces/README.md) | 6. Interfaces in Depth | Interface internals, implicit satisfaction, composition, `any`, type switches, typed nil gotcha |
| [`concurrency/`](./concurrency/README.md) | 7. Go Concurrency | Goroutines, channels, `select`, `WaitGroup`, `Mutex`/`RWMutex`, `-race`, `context`, worker pools |

---

## Quick Toolchain Commands

```bash
# Initialize a module
go mod init go-learning

# Run a program
go run .

# Run with race detector
go run -race .

# Build an executable (ignored by git via .gitignore)
go build
go build -o app.exe

# Inspect escape analysis
go build -gcflags="-m" .

# Format code and check Go version
go fmt ./...
go version
```
