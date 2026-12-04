# Lab Two — C++ Rendezvous

1. **Project Licence:** MIT License (see root `LICENSE`).
2. **Authors of Project:** Milosz Cwynar
3. **How to Install / Run Project:**
   ```bash
   g++ -std=c++11 -pthread rendezvous.cpp Semaphore.cpp -o rendezvous && ./rendezvous
   ```
4. **Required Libraries & Platform Issues:** C++11 compiler (`g++`/`clang++`) with POSIX threads (`-pthread`).
5. **TO DO:**
    - Implement the arrival counter and turnstile logic inside `task()` in `rendezvous.cpp` using `mutexSem` and `barrierSem` so all threads print `"first"` before any print `"second"`.
6. **List of Files:**
    - `rendezvous.cpp` — Multi-threaded rendezvous harness spawning 5 threads.
    - `Semaphore.h` / `Semaphore.cpp` — C++11 counting semaphore implementation.
    - `Makefile1` — Template Makefile for C++11 `-pthread` builds.
