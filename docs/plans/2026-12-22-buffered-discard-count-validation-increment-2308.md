# Increment 2308 — Validate buffered Discard counts during File.Flush

## Scope
Harden the optional buffered-reader Discard contract used by input Flush, including malformed counts and simultaneous errors.

## Findings
- `File.Flush` previously checked `Discard` errors before validating the returned count.
- Negative or oversized counts fell through to the generic short-discard path and were reported as `io.ErrUnexpectedEOF`, obscuring a reader contract violation.
- If a malformed count and a host error arrived together, the count violation was hidden.

## Changes
- [x] Validate `discarded` is within [0, buffered] before handling the returned error.
- [x] Return a descriptive invalid-count error for negative and oversized counts.
- [x] Preserve a simultaneous host error with `errors.Join`.
- [x] Update the existing grouped discard tests in `object/object_test.go`: negative, oversized, partial, ordinary error, and invalid-count-plus-error cases.
- [x] Keep all tests in the existing Object module test file; no new test file.
- [ ] Run focused discard/Flush regressions and `go test ./object -count=1`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results per project instruction.

## Validation
- Source and regression edits: complete.
- Runtime Go tests: pending local execution; remote GitHub file editing is not a Go execution environment. Do not claim tests passed.

## Commits
- Production: `a5d917952ea29876b3de9619eb2a3ba8eec53af9`.
- Regression: `5903a7d15d9248d0a804739fde92e93a50119648`, assertion refinement: `d5ecedd85dbf0814ed8bac7b2a383e0f979158f4`.
