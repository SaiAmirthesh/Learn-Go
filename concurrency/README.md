# Go Concurrency

Notes and simple practice exercises covering **Concurrency** in Go.

Starter code is in [main.go](./main.go).

---

## 1. Processes vs. Threads vs. Goroutines

| Concept | Managed By | Typical Stack Size | Switching Cost |
| --- | --- | --- | --- |
| **Process** | Operating System | Heavy (isolated memory space) | High (OS context switch) |
| **OS Thread** | Operating System | Fixed, relatively large (~MBs) | Medium (kernel switch) |
| **Goroutine** | Go Runtime | Starts tiny (~few KB, grows dynamically) | Very low (user-space switch) |

Because goroutines are lightweight, a single Go program can easily run thousands of concurrent goroutines.

---

## 2. Goroutines

Start a goroutine with the `go` keyword before a function call:

```go
func sayHello(name string) {
    fmt.Println("Hello,", name)
}

func main() {
    go sayHello("Sai") // runs concurrently
    fmt.Println("Main finished")
}
```

> **Note:** If `main()` exits before the goroutine runs, the program terminates immediately. Use a `sync.WaitGroup` or channel to wait for goroutines to finish.

---

## 3. Go Scheduler (G-M-P)

The Go runtime multiplexes many goroutines onto a smaller number of OS threads using the **G-M-P** model (introduced in [internals/README.md](../internals/README.md)):

- **`G` (Goroutine):** Lightweight unit of work with its own stack.
- **`M` (Machine):** OS thread.
- **`P` (Processor):** Logical context holding a local run queue of runnable `G`s (count controlled by `GOMAXPROCS`).

If a goroutine blocks (e.g., on I/O or a channel), the scheduler parks `G` and runs another runnable `G` on the same `M`/`P`, keeping CPU cores busy.

---

## 4. Channels

> *"Do not communicate by sharing memory; instead, share memory by communicating."*

A **channel** is a typed pipe used to send and receive values between goroutines:

```go
ch := make(chan string) // create channel

go func() {
    ch <- "ping" // send into channel
}()

msg := <-ch // receive from channel
fmt.Println(msg)
```

---

## 5. Buffered vs. Unbuffered Channels

- **Unbuffered channel:** `make(chan int)`
  - Send (`ch <- x`) blocks until another goroutine receives (`<-ch`).
  - Acts as a synchronization point between sender and receiver.
- **Buffered channel:** `make(chan int, 3)`
  - Holds up to `3` items before sending blocks.
  - Receive blocks only when the buffer is empty.

Use `close(ch)` (from the sender side) when no more values will be sent, and iterate with `range`:

```go
for val := range ch {
    fmt.Println(val)
}
```

---

## 6. Channel Directions

Function parameters can restrict a channel to **send-only** or **receive-only** for compile-time safety:

```go
func producer(out chan<- int) { // send-only
    out <- 42
    close(out)
}

func consumer(in <-chan int) { // receive-only
    fmt.Println(<-in)
}
```

---

## 7. `select`

`select` waits on multiple channel operations and runs whichever case is ready first (like `switch`, but for channels):

```go
select {
case msg := <-ch1:
    fmt.Println("From ch1:", msg)
case msg := <-ch2:
    fmt.Println("From ch2:", msg)
case <-time.After(1 * time.Second):
    fmt.Println("Timed out")
}
```

Adding a `default:` branch makes `select` non-blocking.

---

## 8. `sync.WaitGroup`

`sync.WaitGroup` waits for a collection of goroutines to finish:

```go
var wg sync.WaitGroup

for i := 1; i <= 3; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        fmt.Println("Worker", id)
    }(i)
}

wg.Wait() // blocks until counter reaches 0
```

> **Tip:** Always call `wg.Add(1)` **before** starting the goroutine, and `defer wg.Done()` inside it.

---

## 9. `sync.Mutex` and `sync.RWMutex`

When multiple goroutines must share and mutate state (e.g., a counter or a map):

- **`sync.Mutex`:** Exclusive lock — only one goroutine at a time.
  ```go
  var mu sync.Mutex
  count := 0

  mu.Lock()
  count++
  mu.Unlock()
  ```
- **`sync.RWMutex`:** Read/write lock — allows **multiple concurrent readers** (`RLock`/`RUnlock`), or **one exclusive writer** (`Lock`/`Unlock`). Useful for read-heavy caches/registries.

---

## 10. Race Conditions and the Race Detector

A **data race** happens when two goroutines access the same memory concurrently and at least one of them writes, without synchronization.

Run Go's built-in race detector during development and tests:

```bash
go run -race ./concurrency/main.go
go test -race ./...
```

---

## 11. Context and Cancellation

The `context` package carries deadlines, cancellation signals, and timeouts across goroutines:

```go
ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
defer cancel()

select {
case <-time.After(2 * time.Second):
    fmt.Println("Work finished")
case <-ctx.Done():
    fmt.Println("Cancelled:", ctx.Err())
}
```

- `context.WithCancel`: manual cancellation via `cancel()`.
- `context.WithTimeout` / `context.WithDeadline`: automatic cancellation after a duration or time.
- Always call `defer cancel()` to avoid leaking timer resources.

---

## 12. Worker Pools

A **worker pool** runs a fixed number of worker goroutines reading jobs from a shared channel:

```go
jobs := make(chan int, 5)
results := make(chan int, 5)

// Start 2 workers
for w := 1; w <= 2; w++ {
    go func() {
        for j := range jobs {
            results <- j * 2
        }
    }()
}

for j := 1; j <= 5; j++ {
    jobs <- j
}
close(jobs)

for i := 0; i < 5; i++ {
    fmt.Println(<-results)
}
```

This limits concurrency so you don't spawn unbounded goroutines under heavy load.

---

## 13. Concurrent Networking (Preview)

Go's `net` package pairs naturally with goroutines. A typical TCP server runs an accept loop and spawns one goroutine per client connection:

```go
for {
    conn, err := listener.Accept()
    if err != nil {
        continue
    }
    go handleConnection(conn) // each client handled concurrently
}
```

We'll build real TCP/UDP/HTTP servers using this pattern in the Networking module.

---

## 14. Practice Problems — Bite-Sized Concurrency

Complete these three short exercises in [main.go](./main.go):

### Part A — `sync.WaitGroup`
- Write `printWorkers()` that launches 3 goroutines (`id = 1, 2, 3`), prints `"Worker <id> done"`, and waits for all 3 with `sync.WaitGroup`.

### Part B — Channels
- Write `sumFromChannel()`:
  - Launch a goroutine that sends numbers `1..5` into an `int` channel and then calls `close(ch)`.
  - Receive all values in the caller using `for n := range ch`, sum them, and print the total (`15`).

### Part C — `sync.Mutex` & Race Detector
- Write `safeCounter()`:
  - Launch 10 goroutines that each increment a shared `counter` 100 times (total = `1000`).
  - Protect `counter` with a `sync.Mutex` and wait with `sync.WaitGroup`.
  - Run with the race detector to verify there are zero data races:
    ```bash
    go run -race ./concurrency/main.go
    ```
