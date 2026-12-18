# Increment 245 — nested Dictionary/Array BOS failure rollback

## Goal
Exercise a deeper failure path than the existing direct malformed-BOS-in-dictionary cases: a Dictionary nested in an Array contains a valid prefix operand and then a malformed BOS payload. Invoke the enclosing composite parser from a non-zero cursor/depth to prove rollback restores the caller's entry state rather than assuming zero.

## Scope
- Add one focused regression test to `parser/parser_test.go`.
- Verify the BOS error remains a `SyntaxError` with the failing token's source position.
- Verify both nested composite frames restore cursor and depth to their entry values.
- Repeat the direct parse to ensure the failed attempt did not consume or mutate the token stream.
- No production changes unless the test exposes a defect.
- Update cumulative plan, status, log, and Parser coverage ledger.

## Completion checklist
- [x] Audit existing Dictionary, nested-composite, malformed-BOS, and rollback tests.
- [x] Identify missing non-zero entry cursor/depth coverage across Dictionary -> Array -> BOS failure.
- [x] Add focused regression test to existing Parser test file.
- [x] Archive plan and update cumulative development records.
- [ ] Run gofmt and focused Parser test.
- [ ] Run `go test ./...`, Race, Vet, and coverage.

## Validation
Runtime validation pending; no local Go execution environment is available through the GitHub integration. CI is non-blocking and will be checked if a workflow run is available.

## Status
Implementation and documentation archived; runtime validation pending.
