# Go Language Fundamentals

Notes covering the basics of Go: introduction, variables, constants, data types, operators, control flow, loops, functions, and user input.

Practice implementations for this section are in [main.go](./main.go).

---

## 1. Introduction to Go

### What is Go?

Go (Golang) is an open-source, statically typed, compiled programming language developed at Google. It is particularly useful for:

- Network programming
- Backend development
- Distributed systems
- Concurrent applications
- Command-line tools
- Cloud infrastructure
- System-level utilities

### Important Characteristics

| Feature | Explanation |
| --- | --- |
| Statically typed | Types are checked at compile time. |
| Compiled | Source code is compiled into machine code. |
| Garbage collected | Automatically manages memory reclamation. |
| Concurrent | Supports lightweight goroutines and channels. |
| Strong standard library | Provides networking, HTTP, cryptography, file handling, etc. |
| Cross-platform | Can compile for different operating systems and architectures. |
| Simple syntax | Designed to keep code readable and maintainable. |

### Why Go for Systems & Network Programming?

Go is well-suited for backend services, CLI tools, and networked systems because it provides:

- TCP and UDP networking.
- Goroutines for handling multiple connections.
- Channels for communication between concurrent tasks.
- Cryptographic libraries.
- Cross-platform compilation.
- Efficient networking and memory management.

---

## 2. First Go Program

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

- **`package main`** — Defines an executable program.
- **`import "fmt"`** — Imports Go's formatting and input/output package.
- **`func main()`** — The entry point of an executable Go program.
- **`fmt.Println()`** — Prints output followed by a newline.

---

## 3. Variables and Constants

### Variable Declaration

Using `var`:

```go
var age int = 20
var name string = "Sai"
```

Using type inference:

```go
var age = 20
var name = "Sai"
```

Using short declaration (inside functions only):

```go
age := 20
name := "Sai"
```

### Zero Values

Variables declared without an explicit initial value receive their type's zero value:

| Type | Zero Value |
| --- | --- |
| `int` | `0` |
| `float64` | `0` |
| `bool` | `false` |
| `string` | `""` |
| pointer | `nil` |
| slice | `nil` |
| map | `nil` |

```go
var age int
var name string
var active bool

fmt.Println(age)    // 0
fmt.Println(name)   // ""
fmt.Println(active) // false
```

### Constants

Constants cannot be changed after declaration:

```go
const PI = 3.14159
const APP_NAME = "GoApp"
```

---

## 4. Basic Data Types

### Integer Types

Signed integers:

```go
var a int = 10
var b int8 = 100
var c int32 = 1000
var d int64 = 100000
```

Unsigned integers:

```go
var x uint = 10
var y uint8 = 255
```

### Floating-Point Types

```go
var price float32 = 99.5
var distance float64 = 123.456
```

### Boolean

```go
var isConnected bool = true
```

### String

```go
var name string = "Go"
```

Strings are immutable byte sequences. For Unicode text, remember that a string's byte length is not necessarily its character count.

### Type Conversion

Go does not automatically convert between different numeric types:

```go
var a int = 10
var b float64 = float64(a)
```

Converting a floating-point number to an integer truncates the fractional part:

```go
var x float64 = 12.8
var y int = int(x)

fmt.Println(y) // 12
```

---

## 5. Operators

### Arithmetic Operators

| Operator | Meaning |
| --- | --- |
| `+` | Addition |
| `-` | Subtraction |
| `*` | Multiplication |
| `/` | Division |
| `%` | Modulus |

```go
a := 10
b := 3

fmt.Println(a + b)
fmt.Println(a - b)
fmt.Println(a * b)
fmt.Println(a / b)
fmt.Println(a % b)
```

> **Note:** Integer division discards the fractional part (`5 / 2` evaluates to `2`). Convert to `float64` for decimal results:
> ```go
> fmt.Println(float64(5) / float64(2)) // 2.5
> ```
> Common mistake: `float64(sum / count)` divides as integers first; write `float64(sum) / float64(count)` instead.

### Comparison Operators

```go
a == b
a != b
a > b
a < b
a >= b
a <= b
```

### Logical Operators

```go
&& // AND
|| // OR
!  // NOT
```

```go
age := 20

if age >= 18 && age <= 60 {
    fmt.Println("Eligible")
}
```

### Assignment Operators

```go
a += 5
a -= 2
a *= 3
a /= 2
a %= 2
```

---

## 6. Conditional Statements

### `if` and `else`

Go does not require parentheses around conditions:

```go
age := 20

if age >= 18 {
    fmt.Println("Adult")
} else {
    fmt.Println("Minor")
}
```

### `else if`

```go
marks := 85

if marks >= 90 {
    fmt.Println("Grade A")
} else if marks >= 75 {
    fmt.Println("Grade B")
} else {
    fmt.Println("Grade C")
}
```

### `switch`

Go automatically exits a matching `switch` case unless you explicitly use `fallthrough`:

```go
day := 2

switch day {
case 1:
    fmt.Println("Monday")
case 2:
    fmt.Println("Tuesday")
case 3:
    fmt.Println("Wednesday")
default:
    fmt.Println("Invalid day")
}
```

---

## 7. Loops

Go uses `for` for all looping constructs.

### Traditional `for` Loop

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

### While-Style Loop

```go
i := 0

for i < 5 {
    fmt.Println(i)
    i++
}
```

### Infinite Loop

```go
for {
    fmt.Println("Running")
}
```

Use `break` to exit.

### `range`

```go
numbers := []int{10, 20, 30}

for index, value := range numbers {
    fmt.Println(index, value)
}
```

If you don't need the index:

```go
for _, value := range numbers {
    fmt.Println(value)
}
```

### `break` and `continue`

```go
for i := 0; i < 10; i++ {
    if i == 5 {
        break
    }

    if i == 2 {
        continue
    }

    fmt.Println(i)
}
```

- `break` terminates the loop.
- `continue` skips the current iteration.

---

## 8. Functions

### Basic Function

```go
func greet() {
    fmt.Println("Hello")
}
```

### Parameters

```go
func add(a int, b int) {
    fmt.Println(a + b)
}
```

Grouped parameter types:

```go
func add(a, b int) {
    fmt.Println(a + b)
}
```

### Return Values

```go
func add(a, b int) int {
    return a + b
}
```

### Multiple Return Values

```go
func calculate(a, b int) (int, int) {
    sum := a + b
    difference := a - b

    return sum, difference
}

sum, difference := calculate(10, 5)
```

### Named Return Values

Optional, useful when they improve readability:

```go
func calculate(a, b int) (sum int) {
    sum = a + b
    return
}
```

### Variadic Functions

Accepts a variable number of arguments:

```go
func add(numbers ...int) int {
    sum := 0

    for _, n := range numbers {
        sum += n
    }

    return sum
}

fmt.Println(add(1, 2, 3))
fmt.Println(add(10, 20, 30, 40))
```

---

## 9. User Input in Go

### `fmt.Scan()`

Reads whitespace-separated values and returns `(count, err)`:

```go
var name string
var age int

fmt.Print("Enter name and age: ")
_, err := fmt.Scan(&name, &age)

if err != nil {
    fmt.Println("Input error:", err)
    return
}

fmt.Println(name, age)
```

### `fmt.Scanln()`

Reads input until a newline:

```go
var name string
fmt.Scanln(&name)
```

### `bufio.Reader`

Use `bufio.Reader` when you need input containing spaces:

```go
package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Enter full name: ")

    name, err := reader.ReadString('\n')

    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    name = strings.TrimSpace(name)

    fmt.Println(name)
}
```

---

## 10. Practice Problems & Local Code

- Write a program to check whether a number is even or odd (`evenOrOdd` in [main.go](./main.go)).
- Find the largest of three numbers (`compare` in [main.go](./main.go)).
- Print the multiplication table of a number (`multiples` in [main.go](./main.go)).
- Calculate the factorial of a number (`fact` in [main.go](./main.go)).
- Build a basic calculator using functions.

Run the practice code in this folder:

```bash
go run ./fundamentals
```
