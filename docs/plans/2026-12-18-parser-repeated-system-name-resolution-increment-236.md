# Increment 236 — repeated BOS system-name references at Parser boundary

## Goal
Verify that repeated references to the same BOS system-name index are resolved independently at the public source-to-AST boundary, including a successful empty-name result.

## Completed
- [x] Confirmed lexer coverage already tests per-object repeated-index resolution and empty-string success; no duplicate Lexer tests added.
- [x] Added `TestParseSourceWithSystemNameResolverRepeatedIndexIsPerOccurrence` to `parser/parser_test.go`.
- [x] The fixture contains Type 3 and Type 6 references to the same index; resolver returns `("", true)` first and `("second", true)` second.
- [x] Asserted two ordered resolver calls for index 42, valid empty literal-name materialization, and Type 6 immediate/non-executable semantics.
- [x] Kept the test in the existing Parser test file; no new test file and no production change.

## Validation
- [ ] Local gofmt, `go test ./parser`, `go test ./...`, Race / Vet, and coverage were not executed; no pass is claimed.
- [ ] GitHub Actions status for the latest documentation commit is pending lookup.

## Status
Implementation and documentation complete; runtime validation remains pending.
