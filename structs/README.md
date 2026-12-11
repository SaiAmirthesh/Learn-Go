# **Go — Structs**

Let's start with **Structs in Go** from scratch. We'll understand the concept, why it exists, how Go stores and handles structs, and then apply it to a practical device management example.

By the end, you should be able to create your own data types and work with collections of structured data.

# **1. Why do we need structs?**

So far, you've worked with individual variables, arrays, slices and maps.

Imagine you're building a device management application.

For every device, you need to store:

- Device ID
- Device name
- IP address
- Port number
- Connection status

One way is to use separate variables:

```
id := 101
name := "Laptop"
ipAddress := "192.168.1.10"
port := 8080
connected := true
```

But imagine managing 100 devices.

You would need to maintain hundreds of individual variables. That becomes difficult.

You could use separate slices:

```
ids := []int{101, 102, 103}
names := []string{"Laptop", "Desktop", "Mobile"}
ports := []int{8080, 8081, 8082}
```

But now you must make sure that the same index always refers to the same device.

That's where structs help.

**A struct is a user-defined data type that groups related fields into one logical unit.**

# **2. Creating your first struct**

Let's define a `Device` struct.

```
package main

import "fmt"

type Device struct {
    ID        int
    Name      string
    IPAddress string
    Port      int
    Connected bool
}

func main() {
    fmt.Println("Hello, Structs!")
}
```

Let's understand the syntax.

```
type Device struct {
    ID        int
    Name      string
    IPAddress string
    Port      int
    Connected bool
}
```

| Keyword                 | Purpose                  |
| ----------------------- | ------------------------ |
| `type`                  | Defines a new type       |
| `Device`                | Name of our custom type  |
| `struct`                | Declares a structure     |
| `ID`, `Name`            | Fields inside the struct |
| `int`, `string`, `bool` | Field data types         |

Notice that a struct can contain different data types.

Unlike arrays, all elements don't need to have the same type.

# **3. Creating struct variables**

Now that we've defined a struct, let's create a variable of that type.

```
func main() {
    var d1 Device

    fmt.Println(d1)
}
```

Output:

```
{0  false 0}
```

The exact printed representation includes all fields in declaration order; their values are their respective zero values.

Why?

Because Go automatically initializes fields with zero values.

| Field     | Zero value |
| --------- | ---------- |
| ID        | `0`        |
| Name      | `""`       |
| IPAddress | `""`       |
| Port      | `0`        |
| Connected | `false`    |

You can also assign values individually.

```
func main() {
    var d1 Device

    d1.ID = 101
    d1.Name = "Laptop"
    d1.IPAddress = "192.168.1.10"
    d1.Port = 8080
    d1.Connected = true

    fmt.Println(d1)
}
```

To access a field, use the dot operator:

```
fmt.Println(d1.Name)
fmt.Println(d1.IPAddress)
```

# **4. Struct literals — The important part**

Instead of declaring a struct and assigning each field separately, you can initialize everything at once.

There are two common approaches.

**A. Named field initialization (recommended)**

```
d1 := Device{
    ID:        101,
    Name:      "Laptop",
    IPAddress: "192.168.1.10",
    Port:      8080,
    Connected: true,
}
```

You explicitly specify which value belongs to which field.

The order doesn't matter.

```
d1 := Device{
    Name: "Laptop",
    ID:   101,
}
```

Unspecified fields receive their zero values.

**B. Positional initialization**

```
d1 := Device{101, "Laptop", "192.168.1.10", 8080, true}
```

Here, the values must follow the exact declaration order, and every field must be supplied.

I recommend named initialization because it is easier to read and maintain.

# **5. Modifying struct fields**

Struct fields behave like ordinary variables.

```
func main() {
    d1 := Device{
        ID:   101,
        Name: "Laptop",
    }

    d1.Name = "Gaming Laptop"
    d1.Connected = true

    fmt.Println(d1.Name)
    fmt.Println(d1.Connected)
}
```

You can also compare fields:

```
if d1.Connected {
    fmt.Println("Device is connected")
}
```

# **6. How structs behave internally — Value semantics**

This is an important concept.

Consider:

```
func main() {
    d1 := Device{
        ID:   101,
        Name: "Laptop",
    }

    d2 := d1

    d2.Name = "Desktop"

    fmt.Println(d1.Name)
    fmt.Println(d2.Name)
}
```

Output:

```
Laptop
Desktop
```

Why didn't `d1.Name` change?

Because **struct assignment copies the struct's field values**.

Conceptually:

**Before assignment**

`d1`

| Field | Value  |
| ----- | ------ |
| ID    | 101    |
| Name  | Laptop |

**After&#x20;**`d2 := d1`

**d1**

ID: 101

Name: Laptop

**d2**

ID: 101

Name: Laptop

Two independent struct values after assignment.

This is different from assigning a slice or map, where the underlying data can be shared.

One important exception: if your struct contains a slice, map or pointer, copying the struct copies that slice header, map reference or pointer too. The referenced data may still be shared.

# **7. Structs with slices**

Now let's combine what we've learned.

What if we want to manage multiple devices?

We can create a slice of structs.

```
func main() {
    devices := []Device{
        {
            ID:        101,
            Name:      "Laptop",
            IPAddress: "192.168.1.10",
            Port:      8080,
            Connected: true,
        },
        {
            ID:        102,
            Name:      "Desktop",
            IPAddress: "192.168.1.11",
            Port:      8081,
            Connected: false,
        },
    }

    for _, device := range devices {
        fmt.Println(device.Name, device.IPAddress)
    }
}
```

Output:

```
Laptop 192.168.1.10
Desktop 192.168.1.11
```

You can append new structs:

```
devices = append(devices, Device{
    ID:   103,
    Name: "Mobile",
})
```

And modify an existing device:

```
devices[0].Connected = false
```

# **8. Structs with maps**

You can also store structs inside maps.

This is especially useful when you want to search for devices using their IDs.

```
func main() {
    devices := make(map[int]Device)

    devices[101] = Device{
        ID:   101,
        Name: "Laptop",
    }

    devices[102] = Device{
        ID:   102,
        Name: "Desktop",
    }

    device, exists := devices[101]

    if exists {
        fmt.Println(device.Name)
    }
}
```

Notice:

```
map[int]Device
```

This means:

- Key: `int`
- Value: `Device`

You now have a device registry.

# **9. A complete example — Device Management**

Let's combine everything into one executable program.

```

package main

import "fmt"

type Device struct {
    ID        int
    Name      string
    IPAddress string
    Port      int
    Connected bool
}

func main() {
    devices := []Device{
        {
            ID:        101,
            Name:      "Laptop",
            IPAddress: "192.168.1.10",
            Port:      8080,
            Connected: true,
        },
        {
            ID:        102,
            Name:      "Desktop",
            IPAddress: "192.168.1.11",
            Port:      8081,
            Connected: false,
        },
    }

    // Display all devices
    for _, device := range devices {
        fmt.Println("--------------------")
        fmt.Println("ID:", device.ID)
        fmt.Println("Name:", device.Name)
        fmt.Println("IP:", device.IPAddress)
        fmt.Println("Port:", device.Port)
        fmt.Println("Connected:", device.Connected)
    }

    // Add another device
    devices = append(devices, Device{
        ID:   103,
        Name: "Mobile",
        IPAddress: "192.168.1.12",
        Port: 8082,
    })

    fmt.Println("Total devices:", len(devices))
}

```
