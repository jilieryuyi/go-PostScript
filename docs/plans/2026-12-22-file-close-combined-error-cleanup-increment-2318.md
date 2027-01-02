# Increment 2318 — File.Close cleanup on combined endpoint failures

## Goal
Strengthen the terminal-state regression for Close when both writer Flush and underlying Closer fail.

## Scope
- Extend the existing `TestFileClosePreservesNestedFlushAndCloseErrorCauses` in `object/object_test.go`; do not add a test file or redundant test function.
- Set the readline recovery marker before Close.
- Assert terminal cleanup clears the marker even when both endpoint operations fail.
- Retain assertions that both nested causes and contextual wrappers survive, both endpoint operations are attempted once, and repeated Close is a no-op.
- Production code changes only if the strengthened regression demonstrates a defect.

## Results
- [x] Extended existing `TestFileClosePreservesNestedFlushAndCloseErrorCauses`; no new test function/file.
- [x] Set the recovery marker before Close and assert it is cleared when both Flush and Close return errors.
- [x] Assert reader, writer, and closer endpoints are released.
- [x] Retained nested error cause, context, call-count, and idempotent second-Close assertions.
- [ ] Local Go test execution pending; CI results are ignored.

## Status
Regression extension and static review complete; local Go validation pending.