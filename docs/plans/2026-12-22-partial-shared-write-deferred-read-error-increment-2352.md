# Increment 2352 — Partial shared write across deferred read-error boundary

## Goal
Verify ordering and availability when a shared ReadWrite endpoint has a deferred non-EOF read error and wrapper pushback, then accepts a partial write that also returns an error.

## Scope
- Extend the existing `sharedPartialWriteErrorStream` fixture with an optional one-shot data-plus-read-error response.
- Add the regression beside existing partial shared write tests in `object/object_test.go`.
- Keep the test in the existing object test file; no new test file.
- Do not change production behavior absent a demonstrated defect.

## Regression sequence and acceptance
1. The shared reader returns `a` together with a non-EOF error; File.Read returns the byte and defers the error.
2. The caller pushes `a` back with `UnreadByte`.
3. A partial shared write commits `b` and returns the configured writer error; the pushback and deferred read error remain intact.
4. `BytesAvailable()` is 1 before consuming pushback, then 0 after pushback is consumed while the deferred read error still blocks the underlying committed byte.
5. The next Read delivers the original deferred read error.
6. Only after error delivery does `BytesAvailable()` report the committed byte; the next Read returns `b`, followed by EOF.

## Implementation
- Test-only fixture and regression update in commit `bc4d6e7f241f47431e803f7e8d175e48a21a6e5c`.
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
