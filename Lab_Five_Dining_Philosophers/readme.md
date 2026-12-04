# Lab Five — Dining Philosophers

1. **Project Licence:** MIT License (see root `LICENSE`).
2. **Authors of Project:** Milosz Cwynar.
3. **How to Install / Run Project:**
   ```bash
   go run "dinPhil(1).go"
   ```
4. **Required Libraries & Platform Issues:** Go standard library (`fmt`, `math/rand/v2`, `sync`, `time`) — requires Go 1.22+.
5. **TO DO:** None — deadlock-free simulation is complete.
6. **List of Files:**
    - `dinPhil(1).go` — Simulates 5 philosophers eating 3 meals each while sharing 5 buffered-channel forks (`make(chan bool, 1)`).