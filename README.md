# bpool

A simple, lightweight buffer pool for Go that reuses byte slices to reduce GC pressure and allocation overhead.

## Installation

```bash
go get github.com/toastsandwich/bpool
```

## Usage

```go
import "github.com/toastsandwich/bpool"

// Create a pool with max 10 buffers, each 1024 bytes.
p := bpool.New(10, 1024)

// Get a buffer from the pool (or allocate a new one if empty).
buf := p.Get()

// Use the buffer ...
// (len(buf) == 1024, cap(buf) == 1024)

// Return the buffer to the pool (discarded if pool is full).
p.Put(buf)
```

## API

- **`New(n, s int) *Pool`** — Creates a new pool with at most `n` buffers of size `s`.
- **`Get() []byte`** — Retrieves a buffer from the pool. If the pool is empty, a new zeroed `[]byte` of size `s` is allocated.
- **`Put(b []byte)`** — Returns a buffer to the pool. If the pool is full, the buffer is discarded (no blocking).

## Why?

Frequent allocation and garbage collection of byte slices can hurt performance in high-throughput or latency-sensitive Go programs. `bpool` keeps a bounded set of pre-allocated buffers alive, recycling them instead of allocating new ones.

## Benchmarks

```
BenchmarkGet-16                     	 9381559	       127.1 ns/op	    1024 B/op	       1 allocs/op
BenchmarkPut-16                     	35468697	        32.30 ns/op	       0 B/op	       0 allocs/op
BenchmarkGetPut-16                  	36820957	        32.70 ns/op	       0 B/op	       0 allocs/op
BenchmarkGetPutDifferentSizes/Size=64-16         	36806364	        32.22 ns/op	       0 B/op	       0 allocs/op
BenchmarkGetPutDifferentSizes/Size=256-16        	35818906	        31.98 ns/op	       0 B/op	       0 allocs/op
BenchmarkGetPutDifferentSizes/Size=1024-16       	36377838	        32.49 ns/op	       0 B/op	       0 allocs/op
BenchmarkGetPutDifferentSizes/Size=4096-16       	36720220	        32.19 ns/op	       0 B/op	       0 allocs/op
BenchmarkGetPutDifferentSizes/Size=16384-16      	35663924	        32.20 ns/op	       0 B/op	       0 allocs/op
BenchmarkParallelGetPut-16                       	23321367	        49.28 ns/op	       0 B/op	       0 allocs/op
```

## License

[MIT](license.md)
