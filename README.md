# Go Programming

Structured notes and practice code for learning Go — from internal runtime mechanics and language fundamentals to concurrency, standard library packages, and networking.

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

3. **Go's Type System** *(Current module)*
   Methods, interfaces, composition, embedding, pointers, generics, error handling.
   - Notes & Practice: [`type-system/README.md`](./type-system/README.md) | [`type-system/main.go`](./type-system/main.go)

4. **Go Concurrency**
   Goroutines, channels, scheduler, mutexes, WaitGroups, select, context and race detection.

5. **Go Standard Library**
   `fmt`, `os`, `io`, `bufio`, `sync`, `context`, `encoding/json`, `net`, `net/http`, `crypto`.

6. **Networking with Go**
   TCP, UDP, sockets, HTTP, WebSockets, connection handling, encryption and protocols.

---

## Repository Structure

| Folder | Module | Contents |
| --- | --- | --- |
| [`internals/`](./internals/README.md) | 1. Go Internals | Compilation pipeline, `go.mod` & toolchain, G-M-P scheduler, `GOMAXPROCS`, stack vs heap, escape analysis, GC, pointers |
| [`fundamentals/`](./fundamentals/README.md) | 2. Go Language Fundamentals | Introduction to Go, variables, constants, data types, operators, conditionals, loops, functions, user input, beginner practice code |
| [`arrays/`](./arrays/README.md) | 2. Go Language Fundamentals | Arrays, slices (`make`, `append`, `copy`, internals), maps (device registry, concurrency notes), comparisons, practice code |
| [`structs/`](./structs/README.md) | 2. Go Language Fundamentals | Struct definitions, zero values, literals, value semantics, slices & maps of structs (`Device`, `Student`) |
| [`type-system/`](./type-system/README.md) | 3. Go's Type System | Methods, value vs pointer receivers, interfaces, composition & embedding, generics, error handling, practice exercise |

---

## Quick Toolchain Commands

```bash
# Initialize a module
go mod init go-learning

# Run a program
go run .

# Build an executable (ignored by git via .gitignore)
go build
go build -o app.exe

# Inspect escape analysis
go build -gcflags="-m" .

# Format code and check Go version
go fmt ./...
go version
```
