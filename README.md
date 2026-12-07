# Learning Go

My notes and code from learning Go, one topic per folder, in the order I learned them. Fifteen topics, from `func main()` through to worker pools and `select`.

> **This repository is an overview.** The notes and the code live in a private repository.

## Roadmap

| # | Topic | What it covers |
| :-: | :--- | :--- |
| 01 | [Introduction](01_introduction/) | `package main`, imports, `func main()`, exported names, compiled vs interpreted, `go run` vs `go build`, `GOOS`/`GOARCH`, `go.mod` |
| 02 | [Basics](02_basics/) | Functions, multiple and named returns, `:=` vs `var`, zero values, static typing, `for` loops, constants, type conversion, format specifiers |
| 03 | [Flow control](03_revision_flow_control/) | The one-folder-one-package rule, `if` with a short statement, `switch`, tagless `switch` as if-else, `fallthrough` |
| 04 | [Defer](04_defer/) | `defer`, LIFO stack order, argument evaluation, cleanup, `panic` and `recover` |
| 05 | [Pointers](05_pointers/) | Reference types, `&` and `*`, pass by value vs pointer, nil pointers, `new` |
| 06 | [Structs](06_structs/) | Structs, literals, pointer to struct, nested and anonymous structs, comparison, exported fields, JSON and struct tags |
| 07 | [Arrays](07_arrays/) | Fixed-size arrays, `[...]`, arrays are copied, 2D arrays |
| 08 | [Slices](08_slices/) | Slicing, len and cap, `make`, `append` growth, nil slice, `copy`, `range`, 2D and 3D slices |
| 09 | [Maps](09_maps/) | Maps, `make`, insert/update/delete, comma ok, iteration order, nil map, word count, map vs struct |
| 10 | [Function values and closures](10_function_values_closures/) | Functions as values, function types, higher-order functions, closures |
| 11 | [Methods](11_methods/) | Methods vs functions, value vs pointer receivers, auto `&`/`*`, methods on non-struct types |
| 12 | [Interfaces](12_interfaces/) | Interfaces, polymorphism, `any`, type assertion and switch, `Stringer`, `error`, `errors.Is`/`As`, `%w` |
| 13 | [Generics](13_generics/) | Type parameters, `comparable` and `any`, custom constraints with `~`, generic types |
| 14 | [Goroutines](14_goroutines/) | The `go` keyword, concurrency vs parallelism, the scheduler, `sync.WaitGroup`, race conditions, `sync.Mutex` |
| 15 | [Channels](15_channels/) | Channels, buffered vs unbuffered, `close` and `range`, directional channels, `select`, timeouts, worker pool, deadlock |

## How it is organised

- **One folder = one topic = one `package main`.** Every folder has its own `func main()` that runs each example in turn, with a heading before each one so the output is easy to follow.
- **A `doc.md` per folder** holds the written notes for that topic, for revision later.
- **The original file** holds what I first wrote while learning. **`*_more.go` files** add further examples on the same topic.

Written against Go 1.22.

Each folder here holds a short `main.go` sample of its topic, runnable with `go run ./02_basics` and so on. They are written for this overview and are not my notes — those, and the code I actually worked through, are private.

## License

All rights reserved. See [LICENSE](LICENSE).
