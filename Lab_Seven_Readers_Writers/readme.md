# Lab Seven — Readers-Writers

1. **Project Licence:** MIT License (see root `LICENSE`).
2. **Authors of Project:** Milosz Cwynar.
3. **How to Install / Run Project:**
   ```bash
   go run readers_writers.go
   ```
4. **Required Libraries & Platform Issues:** Go standard library (`fmt`, `sync`, `time`).
5. **TO DO:** None — complete and runnable.
6. **List of Files:**
    - `readers_writers.go` — Coordinates 3 concurrent readers (`RLock`/`RUnlock`) and 2 exclusive writers (`Lock`/`Unlock`) over 3 iterations each using `sync.RWMutex`.