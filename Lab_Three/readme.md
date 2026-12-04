# Lab Three — Parallel Recursion, Atomics & Barriers in Go

1. **Project Licence:** MIT License (see root `LICENSE`).
2. **Authors of Project:** Milosz Cwynar.
3. **How to Install / Run Project:**
   ```bash
   go run main.go
   go run atomic.go
   go run barrier.go
   ```
4. **Required Libraries & Platform Issues:** Go 1.27+, `golang.org/x/sync/semaphore` (`v0.23.0`).
5. **TO DO:** None — all programs run cleanly.
6. **List of Files:**
    - `main.go` — Sequential vs. parallel divide-and-conquer Fibonacci (`parFib`) with a granularity `cutoff = 25`.
    - `atomic.go` — Lock-free concurrent counter using `sync/atomic.Int64`.
    - `barrier.go` — 10-goroutine barrier built with `sync.Mutex` and `semaphore.Weighted`.
    - `go.mod` / `go.sum` — Go module configuration and dependencies.