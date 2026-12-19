# Increment 799 — Same-start BOS views with mixed zero lengths and capacities

- Branch: `main`
- Focus: `prepareTokenSliceClones` object-table region grouping when multiple BOS sequences expose views beginning at the same backing address.
- Regression shape: same-start object-table views include multiple zero-length views with different capacities and a non-empty view; root discovery order must not change headers or alias identity.
- Test organization: add one bounded fuzz target and seed corpus to existing `parser/parser_test.go`; no new test file.
- Assertions: preserve nil/non-nil and len/cap semantics; preserve common backing slots across same-start views; keep nested BOS graph edges and payload values; detach from caller storage; isolate independent Parser snapshots.
- Production changes: only if a concrete failing regression is established; no speculative refactor.
- Validation: gofmt, fuzz seeds/focused fuzz, `go test ./parser`, `go test ./...`, race, vet. Do not mark checks passed unless actually executed.
- CI: inspect push workflow runs; CI failure or missing run does not block further work.

## Checklist

- [x] Archive this plan before implementation.
- [x] Add grouped regression fuzz test in `parser/parser_test.go`.
- [x] Review same-start slice geometry and root permutations.
- [ ] Run formatting and Go validation; not executed, runtime validation remains pending.
- [x] Record CI lookup and update plan/status documents; Go CI #2636 and Runner Diagnostic #2250 failed. Both jobs exposed no step summaries and log retrieval returned BlobNotFound, so root cause is unavailable.
- [x] Mark implementation complete after the test commit; runtime validation remains separate.
