 📑 Index
1. [**Variables & Constants**](#1-variables--constants)
   * [Declaration Styles & Zero Values](#11-declaration-styles--zero-values)
2. [**Control Flow (Loops)**](#2-control-flow-loops)
   * [For, While-style, and Infinite loops](#21-for-while-style-and-infinite-loops)
3. [**Arrays**](#3-arrays)
   * [Fixed-size and 2D Arrays](#31-fixed-size-and-2d-arrays)
4. [**Slices**](#4-slices)
   * [Dynamic Arrays, Make, and Append](#41-dynamic-arrays-make-and-append)
5. [**Maps**](#5-maps)
   * [Key-Value pairs and "Comma ok"](#51-key-value-pairs-and-comma-ok)
6. [**Range**](#6-range)
   * [Iterating over Collections](#61-iterating-over-collections)
7. [**Functions & Variadic Functions**](#7-functions--variadic-functions)
   * [Multiple Returns and Variadic Params](#71-multiple-returns-and-variadic-params)
8. [**Closures**](#8-closures)
   * [Stateful Functions and Anonymous Scopes](#81-stateful-functions)
9. [**Pointers**](#9-pointers)
   * [By Value vs. By Reference](#91-by-value-vs-by-reference)
10. [**Structs & Composition**](#10-structs--composition)
    * [Embedding and Receiver Functions](#101-embedding-and-receivers)
11. [**Interfaces**](#11-interfaces)
    * [Implicit Implementation and Polymorphism](#111-implicit-implementation)
12. [**Enums (Custom Types)**](#12-enums-custom-types)
    * [Type-safe Constants](#121-type-safe-constants)
13. [**Generics**](#13-generics)
    * [Type Constraints and Reusability](#131-type-constraints)

---

---

## 1. Variables & Constants
**What it is:** Storage locations for data. Go is statically typed but offers shorthand syntax for type inference.

### 1.1 Declaration Styles & Zero Values
* **How it works:** Use `var` for package/function level or `:=` (short declaration) inside functions.
* **Example:**
    ```go
    var age int = 30    // Explicit
    name := "golang"    // Inferred
    const Port = 8080   // Immutable
    ```
* **💡 Interviewer Tricks:**
    * **Zero Values:** What is the default value of a `string`? (It's an empty string `""`, not `nil`).
    * **Unused Variables:** Go will throw a compile error if a local variable is declared but not used.

---

## 2. Control Flow (Loops)
**What it is:** Go only has one looping construct: `for`.

### 2.1 For, While-style, and Infinite loops
* **How it works:** It handles standard loops, "while" logic, and infinite loops depending on the syntax.
* **Example:**
    ```go
    // While-style
    for i <= 3 { i++ }
    
    // Classic
    for i := 0; i < 10; i++ { }
    
    // Infinite
    for { break } 
    ```

---

## 3. Arrays
**What it is:** A numbered sequence of elements of a specific length.

### 3.1 Fixed-size and 2D Arrays
* **How it works:** The size is part of the type. `[3]int` and `[4]int` are different types.
* **Example:**
    ```go
    nums := [3]int{1, 2, 3}
    twoD := [2][2]int{{1, 2}, {3, 4}}
    ```

---

## 4. Slices
**What it is:** A flexible, dynamic view into the elements of an array.

### 4.1 Dynamic Arrays, Make, and Append
* **How it works:** Built with a pointer to an array, a length, and a capacity.
* **Example:**
    ```go
    s := make([]int, 0, 5) // length 0, capacity 5
    s = append(s, 10, 20)
    ```

---

## 5. Maps
**What it is:** Go’s built-in associative data type (Hash Map).

### 5.1 Key-Value pairs and "Comma ok"
* **How it works:** Maps keys to values. Use `make(map[keyType]valueType)`.
* **Example:**
    ```go
    m := map[string]int{"age": 30}
    val, ok := m["price"] // The "Comma ok" idiom
    ```

---

## 6. Range
**What it is:** A keyword used to iterate over elements in various data structures.

### 6.1 Iterating over Collections
* **How it works:** Returns index and value for arrays/slices; key and value for maps.
* **Example:**
    ```go
    for i, char := range "go" {
        fmt.Printf("Index %d, Char %s\n", i, string(char))
    }
    ```

---




<a name="7-functions--variadic-functions"></a>
## 7. Functions & Variadic Functions
**What it is:** The basic building block. Go supports multiple return values and "spread" operators for flexible arguments.

<a name="71-multiple-returns-and-variadic-params"></a>
### 7.1 Multiple Returns and Variadic Params
* **Example:**
    ```go
    // Variadic: accepts any number of ints
    func sum(nums ...int) int {
        total := 0
        for _, n := range nums { total += n }
        return total
    }

    func main() {
        nums := []int{1, 2, 3}
        fmt.Println(sum(nums...)) // Unpack slice into variadic params
    }
    ```
* **💡 Interviewer Tricks:**
    * **The Blank Identifier (`_`):** Always mention using `_` to ignore specific return values to prevent "unused variable" errors.
    * **Unpacking:** You must use `...` when passing a slice into a variadic function.

---

<a name="8-closures"></a>
## 8. Closures
**What it is:** An anonymous function that "closes over" or references variables from outside its own body.

<a name="81-stateful-functions"></a>
### 8.1 Stateful Functions
* **Example:**
    ```go
    func counter() func() int {
        count := 0
        return func() int {
            count++ // References count from outer scope
            return count
        }
    }
    ```
* **💡 Interviewer Tricks:**
    * **State Persistence:** The variable `count` persists even after the `counter()` function has finished executing. This is how you create "private" state in Go.

---

<a name="9-pointers"></a>
## 9. Pointers
**What it is:** Pointers store the memory address of a value instead of the value itself.



<a name="91-by-value-vs-by-reference"></a>
### 9.1 By Value vs. By Reference
* **Example:**
    ```go
    func changeNum(num *int) {
        *num = 5 // Dereferencing: updates value at the address
    }

    func main() {
        n := 1
        changeNum(&n) // Pass the address
    }
    ```
* **💡 Interviewer Tricks:**
    * **"Everything is Pass-by-Value":** This is a classic Go trick. Even when passing a pointer, you are passing the *value of the memory address*.
    * **Nil Pointers:** Accessing a pointer that hasn't been initialized causes a `panic`. Always check if a pointer is `nil` before dereferencing.

---

<a name="10-structs--composition"></a>
## 10. Structs & Composition
**What it is:** Go’s way of grouping data. It uses **Composition** (embedding) instead of traditional Class Inheritance.

<a name="101-embedding-and-receivers"></a>
### 10.1 Embedding and Receivers
* **Example:**
    ```go
    type Customer struct { Name string }
    type Order struct {
        ID string
        Customer // Embedding: Order now has access to Name
    }

    // Pointer Receiver (can modify the struct)
    func (o *Order) ChangeID(newID string) { o.ID = newID }
    ```
* **💡 Interviewer Tricks:**
    * **Value vs Pointer Receiver:** Use a **Pointer Receiver** (`*`) if you need to mutate the struct or if the struct is large (to avoid copying). Use a **Value Receiver** for read-only small structs.

---

<a name="11-interfaces"></a>
## 11. Interfaces
**What it is:** A collection of method signatures. In Go, interfaces are implemented **implicitly**.

<a name="111-implicit-implementation"></a>
### 11.1 Implicit Implementation
* **Example:**
    ```go
    type Paymenter interface {
        Pay(amount float32)
    }

    type Razorpay struct{}
    func (r Razorpay) Pay(amt float32) { /* implementation */ }
    ```
* **💡 Interviewer Tricks:**
    * **Duck Typing:** "If it walks like a duck and quacks like a duck, it's a duck." You don't need an `implements` keyword; if your struct has the required methods, it satisfies the interface automatically.
    * **The Empty Interface (`interface{}`):** It can hold any value. In modern Go, we now use `any` as an alias for `interface{}`.

---

<a name="12-enums-custom-types"></a>
## 12. Enums (Custom Types)
**What it is:** Go doesn't have a built-in `enum` keyword, so we create custom types based on strings or ints.

<a name="121-type-safe-constants"></a>
### 12.1 Type-safe Constants
* **Example:**
    ```go
    type OrderStatus string
    const (
        Prepared OrderStatus = "prepared"
        Delivered OrderStatus = "delivered"
    )
    ```
* **💡 Interviewer Tricks:**
    * **Type Safety:** By creating `type OrderStatus string`, you prevent someone from passing a random string to a function that specifically expects an `OrderStatus`.

---

<a name="13-generics"></a>
## 13. Generics
**What it is:** Allows you to write functions and structures that work with multiple types while maintaining type safety.

<a name="131-type-constraints"></a>
### 13.1 Type Constraints
* **Example:**
    ```go
    // T must be 'comparable' (supports == and !=)
    func printSlice[T comparable](items []T) {
        for _, item := range items { fmt.Println(item) }
    }
    ```
* **💡 Interviewer Tricks:**
    * **`comparable` vs `any`:** `any` allows anything, but `comparable` is required if you need to use the data as a map key or compare it with `==`.
    * **When to use:** Use Generics to reduce code duplication (like a Stack that works for both `int` and `string`), but avoid them if they make the code unnecessarily complex.

---
