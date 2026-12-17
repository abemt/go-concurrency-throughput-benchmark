# Go (Golang) Bounded Worker Pool & Concurrency Benchmark

Idiomatic Go concurrency pattern (bounded goroutine worker pool + context cancellation + typed channels) modeled on the production Python-to-Go core service prototype that delivered a **+200% throughput gain** verified via `pprof`.

## Run Benchmark & Generate CPU Profile
```bash
go test -bench=. -benchmem -cpuprofile=cpu.prof ./internal/worker
go tool pprof -top cpu.prof
```
