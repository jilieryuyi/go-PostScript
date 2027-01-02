# Increment 3676 — dictionary accessor documentation correction

Date: 2026-12-25
Target: `main`

## Change
- [x] Inspect the object dictionary API and its existing tests.
- [x] Correct the exported `Dictionary.Access` GoDoc, which incorrectly described capacity.
- [x] Add the matching maximum-entry-count GoDoc directly above `Dictionary.Capacity`.
- [ ] Run `go test ./...` and `go vet ./object` on a Go-enabled checkout.
- [ ] Run `./coverage.sh`; use measured uncovered functions and source ranges to guide the next coverage increment.
- [ ] Execute and retain evidence from all six Tier-1 fuzz campaigns.

## Scope
Documentation-only correction; no runtime semantics changed. This does not count as coverage evidence.

## Status
**API DOCUMENTATION CORRECTED / TEST AND COVERAGE EVIDENCE PENDING.** User-reported full-suite success is recorded as the current checkpoint; no local Go command is claimed.
