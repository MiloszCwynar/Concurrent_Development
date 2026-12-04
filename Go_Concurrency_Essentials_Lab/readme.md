# Go Concurrency Essentials Lab

1. **Project Licence:** MIT License (see root `LICENSE`).
2. **Authors of Project:** Milosz Cwynar
3. **How to Install / Run Project:**
   ```bash
   go run atomic.go
   go run mutex.go
   go run signalling.go
   go run semaphore.go
   go run sem-ex.go
   ```
4. **Required Libraries & Platform Issues:** Go 1.27+, `golang.org/x/sync/semaphore` (`v0.23.0`).
5. **TO DO:** None — all examples compile and run cleanly.
6. **List of Files:**
    - `atomic.go` — Thread-safe counter using `sync/atomic.Int64`.
    - `mutex.go` — Mutual exclusion using `sync.Mutex`.
    - `signalling.go` — Two-goroutine signalling over an unbuffered channel.
    - `semaphore.go` — Custom buffered-channel semaphore limiting concurrent goroutines.
    - `sem-ex.go` — Bounded worker pool computing Collatz steps with `semaphore.Weighted`.
    - `go.mod` / `go.sum` — Go module dependencies.
