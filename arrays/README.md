# Arrays, Slices, and Maps

Notes covering Go's built-in collection types: fixed-size arrays, dynamically sized slices, and key-value maps.

Practice implementations for this section are in [main.go](./main.go).

---

## 1. Arrays

An array is a fixed-size collection of elements of the same type.

### Declaration and Initialization

```go
var numbers [5]int // 5 integers, all initialized to 0
```

Initialize with values:

```go
numbers := [5]int{10, 20, 30, 40, 50}
```

Infer array length:

```go
numbers := [...]int{10, 20, 30}
```

### Accessing and Traversing Elements

Array indexing starts at zero:

```go
fmt.Println(numbers[0])
fmt.Println(numbers[1])
```

Using a traditional loop:

```go
for i := 0; i < len(numbers); i++ {
    fmt.Println(numbers[i])
}
```

Using `range`:

```go
for index, value := range numbers {
    fmt.Println(index, value)
}
```

### Arrays Are Value Types

Assigning one array to another copies its elements:

```go
a := [3]int{1, 2, 3}
b := a

b[0] = 100

fmt.Println(a) // [1 2 3]
fmt.Println(b) // [100 2 3]
```

### Array Statistics Example

```go
package main

import "fmt"

func main() {
    numbers := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

    var sum int
    largest := numbers[0]
    smallest := numbers[0]

    for _, value := range numbers {
        sum += value

        if value > largest {
            largest = value
        }

        if value < smallest {
            smallest = value
        }
    }

    average := float64(sum) / float64(len(numbers))

    fmt.Println("Sum:", sum)
    fmt.Println("Average:", average)
    fmt.Println("Largest:", largest)
    fmt.Println("Smallest:", smallest)
}
```

---

## 2. Slices

A slice is a dynamically sized, flexible view into an underlying array. Unlike arrays, slices can grow and shrink through operations such as `append`.

### Declaration

```go
var numbers []int // nil slice
```

Using a literal:

```go
numbers := []int{10, 20, 30}
```

Using `make`:

```go
numbers := make([]int, 5)
```

### Understanding `make()`

```go
numbers := make([]int, 3, 5)
```

This creates a slice with length `3` and capacity `5`:

| Property | Meaning |
| --- | --- |
| `len()` | Number of currently accessible elements |
| `cap()` | Capacity available before reallocation is needed |

```go
fmt.Println(len(numbers)) // 3
fmt.Println(cap(numbers)) // 5
```

### Slice Internals

A slice is a descriptor containing:

1. Pointer to an underlying array.
2. Length.
3. Capacity.

```
Slice
+------------------+
| Pointer          |
| Length           |
| Capacity         |
+------------------+
         |
         v
Underlying Array
+----+----+----+----+----+
| 10 | 20 | 30 |    |    |
+----+----+----+----+----+
```

### `append()`

Adds elements to a slice:

```go
numbers := []int{10, 20, 30}

numbers = append(numbers, 40)

fmt.Println(numbers)
```

> **Important:** Always assign the result of `append()` back to the slice. `append` may reuse the existing underlying array or allocate a new one if more capacity is needed.

### Slicing Operations

```go
numbers := []int{10, 20, 30, 40, 50}

numbers[1:3] // [20 30]
numbers[:3]  // [10 20 30]
numbers[2:]  // [30 40 50]
numbers[:]   // All elements
```

The starting index is included; the ending index is excluded.

### Removing an Element and the `...` Operator

Always validate the index before removing an element:

```go
numbers := []int{10, 20, 30, 40}
index := 1

if index >= 0 && index < len(numbers) {
    numbers = append(numbers[:index], numbers[index+1:]...)
}

fmt.Println(numbers) // [10 30 40]
```

Here, `...` expands the second slice (`numbers[index+1:]`) into individual arguments passed to `append()`.

### Slice Copying and Shared Memory

Assigning one slice to another copies the slice descriptor, not the underlying array:

```go
a := []int{10, 20, 30}
b := a

b[0] = 100

fmt.Println(a) // [100 20 30]
fmt.Println(b) // [100 20 30]
```

To create an independent copy, use `copy()`:

```go
a := []int{10, 20, 30}

b := make([]int, len(a))
copy(b, a)

b[0] = 100

fmt.Println(a) // [10 20 30]
fmt.Println(b) // [100 20 30]
```

---

## 3. Maps

A map is a collection of key-value pairs useful for lookups by unique keys (e.g., User ID -> Username, Device ID -> Device Name, Peer ID -> Connection Info, Session ID -> Session Data).

### Declaration and Initialization

```go
var users map[int]string // nil map: readable, but inserting panics
```

Initialize using `make()`:

```go
users := make(map[int]string)
```

Initialize using a map literal:

```go
users := map[int]string{
    1: "Sai",
    2: "Ajay",
    3: "Frank",
}
```

### Adding, Updating, Accessing, and Deleting

```go
users[4] = "Alex"      // Add
users[1] = "Sai Kumar" // Update existing key
fmt.Println(users[1])  // Access
delete(users, 2)       // Delete
```

### Checking Whether a Key Exists

```go
value, exists := users[1]

if exists {
    fmt.Println(value)
} else {
    fmt.Println("User not found")
}
```

### Iterating Over a Map

```go
for key, value := range users {
    fmt.Println(key, value)
}
```

> **Important:** Map iteration order is unspecified. Do not depend on a particular order.

### Device Registry Example

```go
package main

import "fmt"

func main() {
    device := make(map[int]string)

    for i := 0; i < 2; i++ {
        var name string

        fmt.Print("Enter device name: ")

        _, err := fmt.Scan(&name)

        if err != nil {
            fmt.Println("Error:", err)
            return
        }

        device[i+1] = name
    }

    fmt.Println("Device Registry:")

    for key, value := range device {
        fmt.Println(key, value)
    }

    var index int

    fmt.Print("Enter device ID to delete: ")
    fmt.Scan(&index)

    delete(device, index)

    value, exists := device[1]

    if exists {
        fmt.Println("Device 1:", value)
    } else {
        fmt.Println("Device 1 not found")
    }
}
```

### Map Internals and Concurrency

Maps provide average constant-time lookup, insertion, and deletion under typical conditions (the exact implementation can change between Go versions).

> **Important:** Built-in maps are not safe for concurrent reads and writes without synchronization. For concurrent access, consider:
> - `sync.Mutex`
> - `sync.RWMutex`
> - `sync.Map` for suitable use cases

---

## 4. Arrays vs Slices vs Maps

| Feature | Array | Slice | Map |
| --- | --- | --- | --- |
| Structure | Fixed-size collection | Dynamic-sized collection | Key-value collection |
| Access | Index | Index | Key |
| Size | Fixed | Can grow | Dynamic |
| Initialization | `[N]T{}` | `[]T{}` or `make()` | `map[K]V{}` or `make()` |
| Order | Index order | Index order | Unspecified iteration order |
| Common use | Fixed collections | Lists of elements | Fast key-based lookup |

```go
// Array
numbers := [3]int{10, 20, 30}

// Slice
names := []string{"Sai", "Ajay", "Frank"}

// Map
devices := map[int]string{
    1: "Laptop",
    2: "Desktop",
}
```

---

## 5. Common Mistakes to Remember

1. **Writing to a nil map:**
   - Incorrect: `var users map[int]string; users[1] = "Sai"`
   - Correct: `users := make(map[int]string); users[1] = "Sai"`
2. **Forgetting to assign `append()`:**
   - Incorrect: `append(numbers, 40)`
   - Correct: `numbers = append(numbers, 40)`
3. **Invalid slice index when removing:**
   - Always guard `append(numbers[:index], numbers[index+1:]...)` with `if index >= 0 && index < len(numbers)`.
4. **Confusing map values with pointers:**
   - `map[int]string` stores strings; `map[int]*string` stores pointers to strings. Choose based on what you actually need.

---

## 6. Practice Problems & Local Code

All exercises below are practiced in [main.go](./main.go):

- **Arrays:** Create an array of ten integers; calculate the sum and average; find the largest and smallest values.
- **Slices:** Create a slice of names; add a new name using `append()`; remove an element using its index.
- **Maps:** Create a device registry; add device IDs and names; display all devices; delete a device; check whether a device ID exists.

Run the practice code in this folder:

```bash
go run ./arrays
```
