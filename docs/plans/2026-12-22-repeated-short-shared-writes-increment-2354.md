# Increment 2354 — Repeated short shared writes preserve deferred read ordering

## Goal
Verify that successive short writes to a shared ReadWrite endpoint preserve exact byte ordering while wrapper pushback and a deferred non-EOF read error remain outstanding.

## Scope
- Add the regression beside existing shared File tests in `object/object_test.go`.
- Reuse `sharedPartialWriteErrorStream`, which accepts one byte per Write call.
- Do not modify production code or add another test file absent a demonstrated defect.

## Acceptance
1. Read `a` together with a deferred non-EOF error and push `a` back.
2. Issue successive suffix writes: `Write("bcde")`, `Write("cde")`, `Write("de")`, and `Write("e")`.
3. Each call commits only the first byte of its input; the first three calls return `io.ErrShortWrite`, and the final call succeeds.
4. The pushback byte and original deferred read error remain intact across all writes.
5. BytesAvailable reports 1 while only pushback is readable, 0 after pushback is consumed while the error is pending, and 4 after error delivery.
6. The committed output is exactly `bcde`, with no duplicated prefix; the endpoint buffer empties and EOF follows.

## Implementation
- Added `TestReadWriteFileRepeatedShortSharedWritesPreserveDeferredReadErrorOrdering` in `object/object_test.go`.
- Test commit: `28dac11858fc1fbd7cdcadea45cc0bed5b16b0ff`.
- No production code changes and no new test file.

## Validation
- Source-level review completed.
- Focused and full Go tests have not been run in this environment; runtime validation remains pending.
- CI results intentionally ignored per project instruction.

## Progress
- Regression implementation: complete.
- Documentation: complete.
- Runtime validation: pending.
- Overall: implementation complete, verification pending (80%).
