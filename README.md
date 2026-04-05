# go-dsa

Data Structures and Algorithms implemented in Go.

## Structure

```
go-dsa/
├── stack/
│   ├── stack.go       # Stack implementation
│   └── stack_test.go  # Stack tests
└── cmd/
    └── main.go
```

## Data Structures

### Stack

A generic integer stack backed by a Go slice with a fixed capacity.

**Interface**
```go
Push(value int)
Pop() (int, error)
Peek() (int, error)
```

**Utility methods**
```go
GetSize() int
IsEmpty() bool
Clear()
```

**Usage**
```go
s := NewStack(10)
s.Push(1)
s.Push(2)

val, err := s.Pop()  // val = 2
top, err := s.Peek() // top = 1, stack unchanged
```

**Error handling** — `Pop` and `Peek` return an error if called on an empty stack.

## Running Tests

```bash
go test -v ./...
```

## Requirements

- Go 1.18+
