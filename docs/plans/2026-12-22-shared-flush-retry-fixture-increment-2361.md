# Increment 2361 — Correct transient shared Flush retry fixture

## Failure
`TestReadWriteFileSharedFlushFailurePreservesPushbackAndDeferredReadError` expected the second Flush to return the deferred read error, but the shared test stream kept returning its configured output flush error.

## Diagnosis
The sharedFlushAppendStream fixture returns `flushErr` on every Flush call. The test intended to model a transient output failure followed by a successful output flush, after which the pending input-side error should be returned. Production Flush ordering is correct; the fixture did not transition to the intended retry state.

## Change
- Clear `stream.flushErr` after asserting the first failed publishing Flush and before the second Flush.
- Preserve the assertion that the second call reaches input handling, returns the original deferred read error, and does not consume input.
- No production code changes and no new test files.

## Validation
- Source-level diagnosis and diff review: complete.
- Go test execution: pending; not run in this GitHub-only workflow.
- CI results intentionally ignored.

## Progress
- Regression fixture correction: complete.
- Runtime validation: pending.
- Overall: 80%.
