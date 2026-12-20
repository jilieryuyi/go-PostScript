

## Increment 1374 — ASCII85 decoded-capacity integer overflow guard
- [x] Confirmed unchecked capacity arithmetic remains after the Increment 1373 shorthand fix; division-first arithmetic and MaxInt checks are required for 32-bit safety.
- [ ] Add checked capacity helper and positioned lexical-error handling.
- [ ] Add synthetic overflow-boundary tests in existing `lexer/lexer_test.go`; no huge allocation and no new test file.
- [ ] Run and inspect full CI: normal tests, gofmt, Lexer/Parser 100.0% statement coverage, Race, three Fuzz jobs and Vet.
- Plan archive: `docs/plans/2026-12-20-ascii85-capacity-overflow-guard-increment-1374.md`.
