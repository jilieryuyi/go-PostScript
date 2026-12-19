# Increment 931 — valid roots followed by extra top-level closers

## Goal
Verify that a top-level closer appearing after multiple successfully parsed roots is reported at the exact first invalid token, without returning a partial Program or consuming the offending token.

## Scope
- Extend the existing Parser test file; do not add a test file.
- Cover distinct closer kinds after mixed valid roots, including a valid composite root before the error.
- Assert token index/position, error message, current token preservation, depth, and cached failure stability.
- No production change unless the regression demonstrates a defect.

## Checklist
- [x] Inspect existing top-level closer and parser failure-cache tests.
- [x] Added `TestParseValidRootsThenExtraTopLevelClosersPreserveFailureBoundary` to `parser/parser_test.go`.
- [x] Fixture matrix selects the second closer of each kind, after a valid matching composite root.
- [ ] Update development plan, status, log, and this increment plan.
- [x] Checked push CI: Go CI #2825 and Runner Diagnostic #2439 failed; both jobs returned `steps=null` and `logs_url=null`, so root cause is unknown. CI failure did not block progress.
- [ ] Run Go formatting and tests when a Go runtime is available.

## Validation constraints
Do not claim tests or coverage passed without execution.
