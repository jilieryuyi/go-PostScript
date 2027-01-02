# Increment 235 — mixed BOS system-name resolver outcomes

## Goal
Verify Parser source integration when a resolver resolves some BOS system-name references but misses others in the same object sequence.

## Completed
- [x] Audited existing source-level resolved and unresolved tests; neither combined success and miss outcomes in one BOS sequence.
- [x] Added `TestParseSourceWithSystemNameResolverMixedOutcomes` to `parser/parser_test.go`.
- [x] Covered resolved executable Type 3, unresolved literal Type 3, and resolved Type 6 immediately evaluated name references.
- [x] Asserted resolver invocation count/order and exact indices `[7, 8, 9]`.
- [x] Asserted resolved token kinds/values/execution flags and unresolved encoded index/literal metadata.
- [x] Kept tests consolidated; no new test file and no production change.

## Validation
- [ ] Local gofmt, `go test ./parser`, `go test ./...`, Race / Vet, and coverage were not executed; no pass is claimed.
- [x] GitHub Actions lookup for the latest code commit returned no push workflow run.

## Status
Implementation and documentation complete; runtime validation remains pending.
