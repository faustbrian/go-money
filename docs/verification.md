# Verification

[Documentation map](index.md) · [Repository README](../README.md)
[Next: API reference](api.md)

`scripts/check.sh` runs the same checks as CI, with tool versions pinned in
`tools/go.mod`: `go vet`; race-enabled unit, matrix, property,
official-currency, SQL, JSON and differential tests against `govalues/money`
and `Rhymond/money` results recorded in `testdata/maintained_peers.json`;
the glippy lint in `.glippy.toml`; govulncheck; and gosec. The non-releasable
`benchmarks/comparison` module recomputes every recorded result with the live
libraries and fails when they differ. A focused local two-second active fuzz
command is documented in [CONTRIBUTING.md](../CONTRIBUTING.md#verification).

CI also runs the no-float source policy (`verification/check-no-float.sh`), the
documentation check (`verification/check-docs.sh`), a 10,000-iteration fuzz
smoke for the decimal, rate, allocation, JSON, PostgreSQL numeric and locale
formatting targets, gitleaks and an API compatibility check against the pull
request's base.
A skipped, unavailable, or advisory-only substitution for a required gate is
not release evidence.
