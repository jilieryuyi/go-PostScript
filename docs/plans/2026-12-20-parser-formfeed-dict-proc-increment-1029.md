# Increment 1029 — Form-feed comments in Dictionary and Procedure

Date: 2026-12-20
Branch: `main`
Base: `0e970122e4ed11b931812a8f6a4327b4761a699e`

## Goal
Complete the composite-comment regression matrix by checking Form Feed comment termination inside Dictionary and Procedure objects, complementing the Array regression from Increment 1028.

## Scope
- Add one table-driven test function in the existing `parser/parser_test.go`.
- Dictionary case: preserve key/value operands around a Form Feed-terminated comment.
- Procedure case: preserve executable procedure operands around the same comment boundary.
- In both cases assert token order and exact byte-oriented source spans, AST kind/children/value order, and a following top-level integer root.
- No new test file. No production change unless a concrete defect is exposed.

## Checklist
- [x] Inspect existing Dictionary/Procedure trivia tests and confirm they cover LF/CRLF but not Form Feed within operand streams.
- [x] Archive this plan before implementation.
- [x] Add combined Dictionary/Procedure integration regression in the existing Parser test file.
- [x] Review exact token spellings, source offsets/columns, EOF boundary, Dictionary operand order, Procedure executable flag, and trailing root.
- [x] Inspect CI for corrected test commit `cf6a8e07a917ffcbd0a1fdb562346930bb3c5ad2`: Go CI #3096 (`50514186225`) is pending with zero jobs allocated; Runner Diagnostic #2710 (`50514186186`) is queued with one queued job (`Go validation on ubuntu-slim`) and no logs/steps. Combined status has no entries. The initial implementation commit `20cb9c59f7e9dc532b91e5fc44bab15826b9c864` had Go CI cancelled after the fixture correction; no test pass is claimed.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan.
- [ ] Run gofmt and focused/full tests when an execution runner is available; do not claim success without test output.

## Fixture correction
During diff review, the two previous Form Feed fixtures from Increments 1027 and 1028 were found to encode a literal backslash plus `f` instead of an actual Form Feed byte. This increment corrects both to Go's `\\f` escape (runtime byte `0x0c`) and corrects their source-offset assertions remain valid for the intended single-byte separator. The new Dictionary/Procedure cases use the same actual Form Feed byte.
