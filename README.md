Crash Course: Go for Python Developers

Overview

This small project is a hands-on crash course to learn Go (Golang) when you come from a Python background. It contains small, runnable examples grouped into packages: `basics`, `structs`, and `concurrency`. Each package has a short example and tests where appropriate.

Quick setup

Make sure you have Go installed (1.20+ recommended). On macOS with Homebrew:

```bash
brew install go
```

Project commands (run from project root)

- Run the example runner:

```bash
cd /Users/christzh/Desktop/go/crash-course-go
go run ./cmd/runner
```

- Run tests:

```bash
go test ./...
```

- Build a binary:

```bash
go build -o crash-course ./cmd/runner
./crash-course
```

- Format code:

```bash
gofmt -w .
```

What you'll find

- `cmd/runner`: small CLI that orchestrates examples.
- `basics`: variables, functions, error handling, slices, maps.
- `structs`: structs, methods, interfaces and differences from Python classes.
- `concurrency`: goroutines, channels, sync primitives, and example tests.

Python -> Go quick notes

- Python's dynamic typing -> Go's static typing with `go vet` and `go build` catching many errors early.
- Python's exceptions -> Go prefers multiple return values (value, error) and explicit error handling.
- Python classes -> Go `struct` + methods; no inheritance, use composition.
- Python threads -> Go goroutines + channels are lightweight and encourage message passing.

Files

- `go.mod` - module file
- `cmd/runner/main.go` - entrypoint
- `basics/basics.go` + `basics/basics_test.go`
- `structs/structs.go`
- `concurrency/concurrency.go` + `concurrency/concurrency_test.go`
