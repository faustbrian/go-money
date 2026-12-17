# Changelog

All notable changes follow Keep a Changelog conventions. Compatibility follows
semantic versioning after the first tagged release.

## Unreleased

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff, plus the no-float and documentation checks and
  a fuzz smoke. The repository no longer depends on go-library-tools;
  `.golib.yaml`, `modules.json`, `packages.json`, the Makefiles, the cspell
  setup, the API text baselines and the `.verification` evidence are removed.

## 3.0.1 - 2026-12-15

### Changed

- Move the govalues/money and Rhymond/go-money benchmarks into the
  non-releasable `benchmarks/comparison` module. The differential tests now
  compare go-money with recorded peer results, which that module recomputes
  with the live libraries. The money module no longer requires either
  library, so consumers no longer get them in their module graph. No import
  path or API changes.

## 3.0.0 - 2026-10-23

### Changed

- Move the module to `github.com/faustbrian/go-money/v3` and adopt
  `go-international/v5`. `currency.Code` and `locale.Tag` in the public API
  are International v5 types; calculation, rounding, persistence and wire
  behaviour are unchanged and stored encodings need no migration. V2 and v3
  values are distinct types and cannot be mixed in one build. Only the latest
  major receives security fixes.

## Unreleased notes shipped by 2.1.0

### Documentation

- Clarify cash construction versus explicit rounding, automatic-context
  restrictions, weighted remainder ordering, conserved tax components and
  bounded persistence/ownership contracts without changing runtime behavior.

## 2.1.0 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.

## 2.0.2 - 2026-10-07

### Changed

- Adopt the compatible Math v1.1.3 maintenance release without changing exact
  amounts, rounding, allocation, currency identity, or persistence formats.
- Keep reusable CI and setup tooling on one immutable source while retaining
  the configured v1.4.0 CLI.

## 2.0.1 - 2026-10-04

### Changed

- Update International to v1.1.0 for the maintained currency and locale
  dependency.

- Update the locale-formatting dependency `golang.org/x/text` to v0.42.0
  without changing Money's exact amounts, currency identity, or persistence
  representation.

## 2.0.0 - 2026-10-01

### Security

- Bound v2 resource admission for typed decimal and
  integer operands, SQL and PostgreSQL scanner inputs, and total money-bag
  constructor inputs before copying, formatting, or iterative combination.

- Preserve released v1 documentation and compatibility while recording the
  `/v2` semantic import path and separate active API baseline; direct
  consumers remain on v1 until publication.

- Preserve the 256-digit amount boundary at scales 0 and 18, exact decimal
  representation, allocation conservation, and currency/context error
  precedence while rejecting typed numeric inputs before formatting.

### Changed

- Adopt the published Math v1.1.2 arithmetic-budget and rounding fixes while
  retaining Money's exact amounts, contexts, and persistence representation.

- Adopt the checksum-verified `go-library-tools` v1.4.0 CLI and immutable
  reusable workflow, enforce the schema-v2 cohesion contract through the local
  `make cohesion` and required CI gates, and resolve released Golib dependencies
  through their public module identities before any bootstrap fallback, without
  changing the money API or runtime behavior.

- Refresh the three Golib v1.0.0 dependency checksums to their public proxy
  identities so local, hosted, and clean-consumer verification use the same
  immutable module archives.

- Replace copied repository tooling with the checksum-pinned shared contract
  while retaining package-owned policy, API baselines, source-specific
  operations, and verification evidence.

### Documentation

- Correct the support and security policies for the published stable v1 line,
  document sentinel-based error classification and permanent local rejection
  semantics, and add bounded troubleshooting and retry guidance.

- Document the stable-v1 lifecycle and platform boundaries, package selection,
  executable examples, and troubleshooting, with actionable support and
  private security-reporting routes.

- Publish the module's family, capabilities, ownership, lifecycle, supported
  environments, package selection, and delivery status, and link the README and
  catalog to the immutable v1.4.0 ecosystem index and Domain utilities family
  guidance.

- Replace archived monorepo links and completed execution artifacts with a
  standalone, human-oriented documentation structure.

## 1.0.0 - 2026-08-26

### Changed

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Documentation

- Link the package README to package-owned documentation.

### Fixed

- Fixed-context parsing now returns a bounded arithmetic error instead of
  panicking when scale alignment would exceed the maximum amount digits.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-money` identity while preserving its documented API and behavior.
- Refresh local `v0.0.0` owned-module checksums after dependency manifests and
  release notes were normalized; runtime behavior and public APIs are
  unchanged.
- Require exact 100% mutant coverage in the package mutation command while
  retaining the package's explicit behavioral mutants.
- Reuse the repository-provided API compatibility tool during isolated checks
  so mutable local dependency archives never conflict with source checksums.
- Pin unpublished owned modules to exact resolvable revisions so clean
  consumers no longer depend on nonexistent `v0.1.0` tags.
- Refresh owned-module checksums against the final consolidated archives.
- Normalized standalone module metadata against the canonical owned dependency
  graph, including complete checksums for clean consumer resolution.
- Replaced coverage-only defensive exclusions with tested internal invariant
  assertions, while retaining returned errors for every caller-reachable
  invalid input and arithmetic failure.
- Validate the complete pinned currency dataset against the supported money
  scale instead of carrying an unreachable per-call scale branch.
- Make encoding invariants and CLDR fallback parsing directly testable while
  preserving strict duplicate-key, delimiter, and formatted-output bounds.
- Removed the annotation-based defensive-statement coverage exclusion and
  require exact deduplicated coverage for every production package.

### Added

- Caller-defined exact maximum magnitudes for rates while preserving the
  generic one-million default.
- Immutable exact `Money`, `Amount`, `RationalMoney`, `MoneyBag`, rate, ratio,
  context, allocation, tax, discount, conversion, and result values.
- ISO default, custom, cash, and safe automatic precision contexts.
- Deterministic equal and weighted allocation with signed conservation.
- Explicit tax, discount, cash-rounding, and attributed FX boundaries.
- Locale formatting, versioned JSON/text/SQL persistence, PostgreSQL numeric
  support, and reusable `moneytest` laws.
- Property, exhaustive currency, fuzz, race, mutation, coverage, benchmark, and
  compatibility gates.
