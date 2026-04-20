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

### Why this works:
* **The Dot:** In `1. Variables`, the `.` is stripped, so it becomes `#1-variables`.
* **The Ampersand:** In `Variables & Constants`, the `&` is stripped and the double space becomes a single hyphen, making it `#1-variables--constants`.
* **The Parentheses:** In `Loops (For)`, the `(` and `)` are removed, leaving `#2-control-flow-loops`.

Are you seeing any specific error message in the GitHub preview, or is the page just not scrolling when you click?
