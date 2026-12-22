# Increment 2318 — File.Close cleanup on combined endpoint failures

## Goal
Strengthen the terminal-state regression for Close when both writer Flush and underlying Closer fail.

## Scope
- Extend the existing `TestFileClosePreservesNestedFlushAndCloseErrorCauses` in `object/object_test.go`; do not add a test file or redundant test function.
- Set the readline recovery marker before Close.
- Assert terminal cleanup clears the marker even when both endpoint operations fail.
- Retain assertions that both nested causes and contextual wrappers survive, both endpoint operations are attempted once, and repeated Close is a no-op.
- Production code changes only if the strengthened regression demonstrates a defect.

## Acceptance
- [ ] Extend the existing combined-error Close test.
- [ ] Verify marker cleanup and endpoint release after combined errors.
- [ ] Run focused Close tests and Object/full Go tests locally if available; ignore CI results.
- [ ] Update development plan/status and this archive.

## Status
Planned; audit found an opportunity to test the terminal cleanup guarantee on the error path rather than only successful Close.