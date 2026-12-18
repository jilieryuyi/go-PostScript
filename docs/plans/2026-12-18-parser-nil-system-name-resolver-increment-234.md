# Increment 234 — nil system-name resolver API equivalence

## Goal
Lock down the public API contract that `ParseSource` and `ParseSourceWithSystemNameResolver(source, nil)` preserve unresolved BOS system-name references identically.

## Completed
- [x] Confirmed `ParseSource` delegates to `ParseSourceWithSystemNameResolver(source, nil)` and the API documents unresolved-reference preservation.
- [x] Added `TestParseSourceNilResolverMatchesDefaultAPI` to the existing `parser/parser_test.go`.
- [x] Fixture covers executable and literal Type 3 references plus a Type 6 immediately evaluated name reference.
- [x] Asserted deep AST equality between both public APIs.
- [x] Asserted each unresolved `EncodedSystemName` index, literal bit, token kind, and resulting execution attribute.
- [x] Kept tests in the existing Parser test file; no new test file and no production change.

## Validation
- [ ] `gofmt`, `go test ./parser`, `go test ./...`, Race / Vet, and coverage were not executed locally; no pass is claimed.
- [x] Checked GitHub Actions for the latest code commit; no push workflow run was returned.

## Status
Implementation and documentation complete; runtime validation remains pending.
