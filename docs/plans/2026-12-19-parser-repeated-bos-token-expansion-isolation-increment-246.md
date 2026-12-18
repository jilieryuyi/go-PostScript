# Increment 246 — repeated BOS sequence across independent tokens

## Goal
Verify that two independent BOS tokens referencing the same cyclic object sequence each materialize a fresh AST expansion, reset cycle-path state, and retain their own source span.

## Scope
- Add one focused Parser regression test in `parser/parser_test.go`.
- Reuse one self-referential Type 9 sequence in two BOS tokens in the same token stream.
- Assert both expansions terminate independently, have independent AST nodes, and retain token-specific source positions.
- Mutate the first expansion and ensure the second is unaffected.
- No production changes unless the test exposes a defect.
- Update cumulative plan, status, log, and Parser coverage ledger.

## Completion checklist
- [x] Audit existing cycle, top-level root, AST isolation, and cross-token clone tests.
- [x] Identify missing same-sequence / separate-BOS-token expansion case.
- [x] Add focused regression test in the existing Parser test file.
- [x] Archive plan and update cumulative development records.
- [ ] Run gofmt and focused Parser test.
- [ ] Run `go test ./...`, Race, Vet, and coverage.

## Validation
Runtime validation pending; no local Go execution environment is available through the GitHub integration. CI is non-blocking and will be checked if a workflow run is available.

## Status
Implementation and documentation archived; runtime validation pending.
