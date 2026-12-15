# Money comparison benchmarks

This non-releasable module isolates comparison dependencies from the public
`github.com/faustbrian/go-money/v3` module, so consumers do not inherit
`govalues/money` or `Rhymond/go-money` in their module graph.

- `benchmark_test.go` measures the same EUR addition in go-money, govalues and
  Rhymond after a correctness gate. The libraries use different numeric
  representations, so the figures are not like-for-like.
- `differential_test.go` recomputes every govalues and Rhymond result recorded
  in [`testdata/maintained_peers.json`](../../testdata/maintained_peers.json)
  and fails when the live libraries disagree. The money module's differential
  tests compare go-money with that file, so they test the code in the checkout
  on every run.

`make check`, `make ci` and the shared CI workflow run every module with
`GOWORK=off`. There this module builds against the go-money release named in
its `go.mod`; it checks the peers, not the checkout's go-money code. After a
peer upgrade, review the change and regenerate the recorded results from the
repository root:

```sh
(cd benchmarks/comparison && GOWORK=off go test . -run TestMaintainedPeerResults -update-peers)
go test -run '^$' -bench . -benchmem ./benchmarks/comparison/...
```

The benchmark command uses the repository's `go.work`, so the go-money cases
measure the checked-out code.
