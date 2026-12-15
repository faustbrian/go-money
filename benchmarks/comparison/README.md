# Money comparison benchmarks

This non-releasable module isolates comparison dependencies from the public
`github.com/faustbrian/go-money/v3` module, so consumers do not inherit
`govalues/money` or `Rhymond/go-money` in their module graph.

- `benchmark_test.go` measures the same EUR addition in go-money, govalues and
  Rhymond after a correctness gate. The libraries use different numeric
  representations, so the figures are not like-for-like.
- `differential_test.go` compares signed fixed-scale addition, subtraction,
  equal splits and currency-mismatch rejection with both libraries.

From the repository root, `go.work` builds this module against the local
go-money source. Run with:

```sh
go test ./benchmarks/comparison/...
go test -run '^$' -bench . -benchmem ./benchmarks/comparison/...
```
