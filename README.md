# Go Programming Exercises

A collection of practical Go programming exercises designed to explore common programming challenges, Go-specific concepts, and potential pitfalls. This repository serves as both a learning resource and a reference for understanding Go's behavior in various scenarios.

## Table of Contents

- [Overview](#overview)
- [Getting Started](#getting-started)
- [Exercise Categories](#exercise-categories)
- [Exercise List](#exercise-list)
- [Running the Exercises](#running-the-exercises)
- [Key Learning Concepts](#key-learning-concepts)
- [Exercise Descriptions](#exercise-descriptions)
- [Best Practices Demonstrated](#best-practices-demonstrated)
- [Common Pitfalls Explored](#common-pitfalls-explored)
- [Contributing](#contributing)
- [Learning Resources](#learning-resources)
- [License](#license)

## Overview

This repository contains carefully crafted Go programming exercises that demonstrate:

- **Core Go Concepts**: Arrays, slices, channels, pointers, and memory management
- **Common Pitfalls**: Variable scoping issues, pointer problems, and slice gotchas
- **Problem-Solving Techniques**: Algorithm implementations and data structure manipulations
- **Concurrent Programming**: Channel usage and goroutine synchronization
- **Memory Management**: Understanding Go's memory layout and garbage collection

Each exercise includes both **incomplete** and **complete** implementations to demonstrate proper solutions and common mistakes.

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Basic understanding of Go programming fundamentals
- Text editor or IDE (VS Code, GoLand, vim, etc.)

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd go-exercise

# Initialize Go module (already created)
go mod tidy

# Test installation by running an exercise
go run palindrome/palindrome.go
```

### Quick Start

```bash
# Run individual exercises
go run array/array.go
go run slices/slices.go
go run channels/channels.go

# Build all exercises to check for compilation errors
go build ./...
```

## Exercise Categories

### 🔤 **Algorithm & Logic**
- String manipulation and pattern recognition
- Recursive vs iterative implementations

### 📊 **Data Structures**
- Array and slice operations
- Memory layout and capacity management

### ⚡ **Concurrency**
- Channel communication patterns
- Goroutine synchronization issues

### 🧠 **Memory & Performance**
- Pointer semantics and memory addresses
- Memory size calculations and optimization

## Exercise List

| Exercise | Category | Concept | Difficulty | Key Learning |
|----------|----------|---------|------------|--------------|
| **[Palindrome](#palindrome)** | Algorithm | String processing | 🟢 Beginner | Iterative vs recursive approaches |
| **[Array](#array)** | Data Structures | Pointer semantics | 🟡 Intermediate | Variable scope in range loops |
| **[Slices](#slices)** | Data Structures | Slice behavior | 🔴 Advanced | Capacity, length, and underlying arrays |
| **[Channels](#channels)** | Concurrency | Channel communication | 🟡 Intermediate | Pointer sharing in goroutines |
| **[Size of Slices](#size-of-slices)** | Memory | Memory layout | 🟡 Intermediate | Memory calculations and reflection |

## Running the Exercises

### Individual Exercise Execution

```bash
# Palindrome - String algorithm exercise
go run palindrome/palindrome.go

# Array - Pointer semantics and memory addresses
go run array/array.go

# Slices - Advanced slice behavior and gotchas
go run slices/slices.go

# Channels - Concurrent programming with pointers
go run channels/channels.go

# Size of Slices - Memory calculation techniques
go run sizeofslices/sizeofslices.go
```

### Batch Testing

```bash
# Run all exercises sequentially
find . -name "*.go" -path "./*/main" -exec go run {} \;

# Build all packages to verify compilation
go build ./...

# Run with race detection (for concurrent exercises)
go run -race channels/channels.go
```

## Key Learning Concepts

### 1. **Variable Scoping in Range Loops**
Understanding how loop variables behave when their addresses are captured.

### 2. **Slice Internals**
- Length vs Capacity
- Underlying array sharing
- Memory reallocation behavior

### 3. **Pointer Semantics**
- When and why addresses change
- Reference vs value semantics
- Memory safety considerations

### 4. **Concurrent Programming**
- Safe data sharing between goroutines
- Channel closing patterns
- WaitGroup synchronization

### 5. **Memory Management**
- Understanding Go's memory layout
- Calculating actual memory usage
- Performance optimization techniques

## Exercise Descriptions

### Palindrome
**File:** [`palindrome/palindrome.go`](palindrome/palindrome.go)

**Concept:** String processing algorithms

**Problem:** Implement palindrome detection using both iterative and recursive approaches.

**Key Features:**
- Case-insensitive comparison
- Two different algorithmic approaches
- Edge case handling for short strings

```bash
go run palindrome/palindrome.go
# Expected output: true, true
```

**Learning Points:**
- String manipulation techniques
- Recursive algorithm design
- Performance comparison between approaches

### Array
**File:** [`array/array.go`](array/array.go)

**Concept:** Pointer semantics and variable scoping

**Problem:** Demonstrates the common pitfall of capturing loop variable addresses.

**Key Features:**
- `incomplete3()`: Shows the wrong way (all pointers point to the same address)
- `complete3()`: Shows the correct way (each pointer has its own address)

```bash
go run array/array.go
# Observe the different memory addresses and final values
```

**Learning Points:**
- Range loop variable reuse
- Pointer capture gotchas
- Memory address behavior

### Slices
**File:** [`slices/slices.go`](slices/slices.go)

**Concept:** Advanced slice behavior and memory management

**Problem:** Explores slice capacity, length, and underlying array relationships.

**Key Features:**
- **Q1:** Slice sharing with capacity expansion
- **Q2:** Memory reallocation during append operations
- **Q3:** Sub-slicing and capacity calculations

```bash
go run slices/slices.go
# Study the output to understand slice behavior
```

**Learning Points:**
- Slice header structure (pointer, length, capacity)
- When slices share underlying arrays
- Memory reallocation triggers
- Sub-slice capacity calculations

### Channels
**File:** [`channels/channels.go`](channels/channels.go)

**Concept:** Concurrent programming and pointer sharing

**Problem:** Demonstrates safe and unsafe ways to share data through channels.

**Key Features:**
- `incomplete()`: Shows the wrong way (sharing loop variable address)
- `complete()`: Shows the correct way (creating new variable instances)

```bash
go run channels/channels.go
# Compare the outputs of both approaches
```

**Learning Points:**
- Safe concurrent data sharing
- Channel closing best practices
- WaitGroup synchronization
- Pointer safety in goroutines

### Size of Slices
**File:** [`sizeofslices/sizeofslices.go`](sizeofslices/sizeofslices.go)

**Concept:** Memory calculations and Go's type system

**Problem:** Calculate the actual memory usage of slice data (not just the slice header).

**Key Features:**
- Slice header size calculation
- Two methods for calculating data size
- Use of `unsafe` package and reflection

```bash
go run sizeofslices/sizeofslices.go
# Output: 24, 24, 32, 32 (header sizes and data sizes)
```

**Learning Points:**
- Go's slice header structure
- Memory calculation techniques
- Using `unsafe.Sizeof()` and reflection
- Distinguishing between header and data memory

## Best Practices Demonstrated

### 1. **Safe Concurrent Programming**
```go
// ✅ Correct: Create new variable
for _, value := range array {
    v := value  // Create new variable
    ch <- &v    // Safe to share address
}
```

### 2. **Proper Error Handling**
```go
// Always handle edge cases
if len(input) <= 1 {
    return false  // Handle empty/single character strings
}
```

### 3. **Memory-Aware Programming**
```go
// Calculate actual memory usage, not just header size
dataSize := unsafe.Sizeof(slice[0]) * uintptr(len(slice))
```

### 4. **Resource Management**
```go
// Always close channels when done
defer close(ch)
```

## Common Pitfalls Explored

### 1. **Range Loop Variable Capture**
**Problem:** All goroutines/pointers reference the same variable
```go
// ❌ Wrong
for _, value := range array {
    go func() { 
        fmt.Println(&value) // Same address every time!
    }()
}
```

### 2. **Slice Capacity Misunderstanding**
**Problem:** Not understanding when slices share underlying arrays
```go
// Slices may share arrays until capacity is exceeded
x := []int{1, 2, 3, 4}  // len=4, cap=4
y := x                   // Shares same underlying array
x = append(x, 5)         // Triggers reallocation, x and y diverge
```

### 3. **Channel Resource Leaks**
**Problem:** Forgetting to close channels or wait for goroutines
```go
// ❌ Missing close(ch) and improper WaitGroup usage
```

### 4. **Pointer Lifecycle Issues**
**Problem:** Pointers outliving their intended scope
```go
// Be careful with addresses of local variables
```

## Project Structure

```
go-exercise/
├── palindrome/           # String algorithm exercise
│   └── palindrome.go    # Iterative and recursive palindrome detection
├── array/               # Pointer semantics exercise
│   └── array.go         # Range loop variable capture demonstration
├── slices/              # Advanced slice behavior exercise
│   └── slices.go        # Capacity, length, and memory sharing
├── channels/            # Concurrent programming exercise
│   └── channels.go      # Safe data sharing through channels
├── sizeofslices/        # Memory calculation exercise
│   └── sizeofslices.go  # Memory usage calculation techniques
├── go.mod               # Go module definition
├── LICENSE              # MIT License
└── README.md            # This documentation
```

## Contributing

Contributions are welcome! Here's how you can help improve this exercise collection:

### Adding New Exercises

1. **Fork the repository**
2. **Create a new exercise directory**: `mkdir new-exercise`
3. **Implement the exercise** following the established pattern:
   ```go
   // Include both problematic and correct implementations
   func incomplete() { /* Demonstrate the pitfall */ }
   func complete() { /* Show the correct solution */ }
   ```
4. **Add comprehensive comments** explaining the concepts
5. **Update this README** with exercise details
6. **Test thoroughly** and provide expected outputs

### Exercise Guidelines

- **Focus on practical problems** developers actually encounter
- **Include both wrong and right approaches** to highlight common mistakes
- **Add detailed comments** explaining the "why" behind the behavior
- **Provide clear learning objectives**
- **Test with different Go versions** when relevant

### Documentation Standards

- Update the exercise table with new entries
- Include expected outputs and learning points
- Explain the underlying Go concepts
- Provide references to official documentation

## Learning Resources

### Go Fundamentals
- [A Tour of Go](https://tour.golang.org/) - Interactive introduction
- [Effective Go](https://golang.org/doc/effective_go.html) - Official best practices
- [Go by Example](https://gobyexample.com/) - Practical examples

### Advanced Topics
- [Go Memory Model](https://golang.org/ref/mem) - Concurrency semantics
- [Go Slices Usage and Internals](https://blog.golang.org/slices-intro) - Deep dive into slices
- [Concurrency Patterns](https://blog.golang.org/pipelines) - Advanced concurrency

### Performance and Memory
- [Profiling Go Programs](https://blog.golang.org/pprof) - Performance analysis
- [Understanding Go's Memory Usage](https://blog.golang.org/ismmkeynote) - Memory management

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

### MIT License Summary

The MIT License is a permissive free software license that allows you to:

- ✅ **Use** - Use the code for any purpose
- ✅ **Modify** - Make changes to the code
- ✅ **Distribute** - Share the original or modified code
- ✅ **Sublicense** - Include in proprietary software
- ✅ **Sell** - Use in commercial projects

**Requirements:**
- Include the original copyright notice and license text

**Limitations:**
- No warranty or liability protection for the authors

---

## Support and Community

### Getting Help

If you encounter issues or have questions:

1. **Check the comments** in each exercise file for detailed explanations
2. **Run the code** and observe the outputs
3. **Compare incomplete vs complete** implementations
4. **Open an issue** for bugs or unclear explanations

### Contributing Ideas

We welcome exercises covering:
- **Interface design patterns**
- **Error handling strategies**
- **Performance optimization techniques**
- **Testing methodologies**
- **Package organization**

### Recognition

This project aims to help developers:
- **Avoid common Go pitfalls**
- **Understand Go's unique characteristics**
- **Write more efficient and safe code**
- **Learn through practical examples**

**Happy learning and coding!** 🚀

---

*Remember: The best way to learn is by making mistakes in a safe environment. These exercises are designed to let you explore Go's behavior without consequences.*
