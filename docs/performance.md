# Performance

[Documentation map](index.md) · [Repository README](../README.md)
[Next: API reference](api.md)

Correctness and bounds take precedence over allocation count. Exact
arbitrary-precision arithmetic is expected to cost more than fixed `int64`
money implementations.

The benchmark suite gates identical EUR addition results before timing
`money`, `govalues/money`, and `Rhymond/money`. On an Apple M4 Max with Go
1.26.5, a 100-iteration local sample measured approximately 587 ns/op and 21
allocations for `money`, 12 ns/op and zero allocations for `govalues/money`,
and 337 ns/op and two allocations for `Rhymond/money`. These figures are not
portable performance promises.

The peer benchmarks live in the non-releasable `benchmarks/comparison` module,
so go-money consumers do not inherit either peer library. Run them from the
repository root with
`go test -run '^$' -bench . -benchmem ./benchmarks/comparison/...`.

The ordinary test suite separately compares signed fixed-scale addition,
subtraction, equal splits, and currency-mismatch rejection with the recorded
results of both mature packages in `testdata/maintained_peers.json`, which the
comparison module recomputes with the live libraries. Weighted allocation and cash-rounding policies use independent
conservation and hand-calculated matrices because those policies are not
identical across packages.

The `benchmark` gate runs the benchmark suite on the target architecture after
its correctness preflight. Benchmark results are valid only when that
preflight passes. Prefer minor-unit fixed operations for hot paths and retain
rational results only until the required boundary.

Run `golib check --module .` or `make check-full` for explicit full assurance.
Ordinary `make check` and `make ci` use bounded local checks and do not run the
benchmark campaign. The shared tool reports benchmark output and keeps its
Go caches and temporary files task-owned.
