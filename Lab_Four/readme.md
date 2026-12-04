# Lab Four — Barrier ADTs in Go

1. **Project Licence:** MIT License (see root `LICENSE`).
2. **Authors of Project:** Milosz Cwynar.
3. **How to Install / Run Project:**
   ```bash
   go run barrierStruct.go
   go run barrier2.go
   ```
4. **Required Libraries & Platform Issues:** Go standard library (`fmt`, `math/rand/v2`, `sync`, `time`) — requires Go 1.22+.
5. **TO DO:** None — both single-use and reusable two-phase barriers are complete.
6. **List of Files:**
    - `barrierStruct.go` — Single-phase barrier ADT synchronizing 5 goroutines (`WorkWithRendezvous`).
    - `barrier2.go` — Reusable two-phase barrier ADT (`enter` and `exit` channels) synchronizing 10 goroutines across 2 rounds.