# Increment 1213 — Lexer, object model, parser, and VM CI remediation

- Branch: `main`
- Status: Source/test remediation committed; CI #3319 pending
- Scope: Address deterministic failures observed in CI #3302/#3305, keep module tests consolidated, and retain the Lexer/Parser 100% statement-coverage gate.

## Plan
- [x] Inspect complete CI #3302 job diagnostics rather than relying on the summary.
- [x] Correct Lexer test expectations for byte offsets after whitespace and for exact token source spelling.
- [x] Correct ASCII85 boundary fixtures to use actual CRLF bytes and decoded zero bytes.
- [x] Correct malformed BOS recovery fixture so integer and name are separated by a PostScript delimiter.
- [x] Implement textual PostScript boolean literal recognition for `true` and `false`; add positive and near-miss tests.
- [x] Fix composite identity uniqueness: zero-sized Go values may share pointer addresses, so `object.Identity` now has non-zero size.
- [x] Correct object permission tests: ReadOnly may be restricted to ExecuteOnly, and ReadOnly still permits execute-only snapshots.
- [x] Correct object nested-view tests whose fixtures did not overlap or whose expected detached view incorrectly observed post-reallocation writes.
- [x] Correct parser clone test to exercise supported byte-slice cloning directly rather than passing an invalid `[]byte` payload as a lexer String token.
- [x] Correct parser cycle fixture to use an ArrayStart token and assert the actual cycle-closing AST shape.
- [x] Align parser precondition error assertions with the token kind's canonical spelling.
- [x] Detect context stack pointer replacement immediately after operator callbacks, including callbacks that also return an error or panic.
- [x] Correct VM tests for stopped's boolean result, bound-operator isolation, executable name alias setup through `cvx`, and nested stopped/repeat arithmetic.
- [x] Keep tests in existing `lexer/lexer_test.go`, `parser/parser_test.go`, `object/object_test.go`, and `vm/vm_test.go`; no new module test files.
- [x] Commit all changes directly to `main`.
- [ ] Verify latest CI #3319 gofmt, package tests, and coverage.
- [ ] Repair remaining BOS envelope/reference-boundary failures based on latest logs; distinguish malformed test fixtures from decoder defects.
- [ ] Verify race, all three fuzz targets, and vet.
- [ ] Achieve and verify 100.0% Lexer and Parser statement coverage.

## Findings from CI #3302
- Lexer had 100.0% statement coverage but multiple failing behavioral assertions.
- Several failures were invalid expectations/fixtures: the test expected a token to start before intervening whitespace, expected ASCII85 Text to include following whitespace, used literal backslash-r/backslash-n instead of CRLF, expected printable ASCII85 payload text instead of decoded bytes, and omitted a delimiter between integer and name in a BOS recovery fixture.
- The source scanner did not recognize textual `true`/`false` as Boolean tokens; this was an implementation gap and is now fixed.
- Object tests incorrectly treated ReadOnly-to-ExecuteOnly as permission escalation, expected ReadOnly to block execution, and used disjoint child slices while asserting shared writes.
- Distinct zero-sized `Identity` allocations can compare equal in Go; the runtime identity token now occupies non-zero storage.
- Parser tests included an invalid String token payload (`[]byte` although parser validation requires `string`) and a cyclic array fixture without an ArrayStart token.
- VM diagnostics exposed incomplete detection of replaced context stack pointers when the same operator callback also failed; integrity checking now includes context stack and permanent dictionary pointers.

## Changes
- Lexer: textual boolean scanning and focused tests; corrected deterministic recovery/UTF-8/ASCII85/BOS fixtures.
- Object: non-zero-sized composite identity token; access, alias-view, and cycle fixtures corrected.
- Parser: byte clone helper test, cycle expansion expectations, and precondition diagnostic expectations corrected.
- VM: operator callback integrity checks include all protected context stack pointers; tests corrected to model executable aliases and stopped semantics accurately.

## Test organization
No new test files. Keep all Lexer, Parser, Object, and VM regression tests grouped in their existing module-level test files.

## Validation
- [x] Changes committed to `main`.
- [ ] Latest CI #3319 is pending; no package, race, fuzz, vet, or coverage pass is claimed yet.
