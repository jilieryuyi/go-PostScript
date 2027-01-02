# Increment 1114 — Shared cyclic BOS depth preflight across procedure/dictionary contexts

## Goal
Extend the shared cyclic BOS payload depth-boundary regression beyond array-only enclosing contexts. Reuse one BOS payload pointer first inside a procedure and then inside a dictionary containing a procedure. The shallow occurrence reaches the exact depth boundary; the deeper occurrence must fail during whole-stream preflight before its Resolver callback.

## Scope
- Add one focused regression to existing `parser/parser_test.go`.
- No new test file and no production changes unless the regression exposes a defect.
- Verify shared payload identity, first-occurrence Resolver side effect, second-occurrence depth failure and position, nil Program, parser state rollback, and cached error identity.

## Checklist
- [x] Refresh main, development records, parser implementation, and shared-BOS depth tests.
- [x] Identify missing context combination: shared cyclic BOS payload under procedure then dictionary/procedure nesting; existing cross-depth test uses array-only enclosing composites.
- [x] Archive plan before implementation.
- [x] Add regression in `parser/parser_test.go`.
- [x] Verify only the shallow occurrence invokes Resolver and the deeper occurrence fails at its BOS token.
- [x] Update plan index, status, and log with commit and CI observations.
- [x] Inspect CI jobs/logs; do not claim tests passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Existing `TestParseReusedCyclicBOSPayloadAcrossEnclosingDepths` covers array-only outer nesting with shared cyclic payload.
- `parseComposite` and `parseDictionary` each increase Parser depth; BOS materialization starts at `p.depth+2`.
- Increment 1113 test commit: `2be6b4857ce651a8d1fe1aa06c9429c2c79edb52`.
- Latest Increment 1113 CI: Go CI `50532530664` pending with no jobs; Runner Diagnostic `50532530695` queued with no steps/log URL. No executable test output.

## Implementation
- Added `TestParseSharedCyclicBOSPayloadAcrossProcedureDictionaryDepths` to existing `parser/parser_test.go`.
- The exact same cyclic `BinaryObjectSequenceData` pointer is used first inside a procedure and then inside a dictionary containing a procedure.
- With maxDepth=5, the first occurrence reaches the valid boundary and resolves once; the deeper occurrence fails preflight at its BOS token without a second Resolver call.
- Asserts nil Program, error position/message, cursor/depth rollback, and cached error identity.
- Test commit: `36e9d43189cd06551e29f56e0bde32838a8cf0e7`.
- No production changes and no new test file.
## CI observation
- Go CI run `50532748466` (#3221): pending with an empty Jobs list.
- Runner Diagnostic run `50532748463` (#2835): queued; validation job `155922741328` has no steps/log URL.
- No executable test output is available. Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
