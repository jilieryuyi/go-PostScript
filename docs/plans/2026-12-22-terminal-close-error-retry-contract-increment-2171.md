# Increment 2171 — Preserve terminal Close errors and reject retries

## Contract
- The first operation that observes EOF still attempts terminal Close and returns the host Close/Flush error if it fails.
- The File remains terminally closed even when Close returns an error.
- A subsequent read, readline, or token operation on a file whose terminal Close failed returns a closed-file error that wraps the original Close error.
- A normally closed readable file retains ordinary EOF behavior.
- Retrying never invokes the host closer a second time.
- Operator errors preserve the operand stack and readline destination.

## Changes
- Add a persistent terminal close error field and thread-safe CloseError accessor.
- Store the joined Flush/Close error (or whichever single error occurred) before returning from File.Close.
- Update readStreamByteWithEOFPolicy to distinguish normal closed EOF from a prior failed terminal Close, including the close-race normalization path.
- Update existing read/readline/token combined lifecycle tests in vm/vm_test.go; do not add test files.

## Progress
- [x] Implement persistent terminal Close error state.
- [x] Return closed-file error on read/readline/token retries after failed terminal Close.
- [x] Update direct read/readline, CR-lookahead, and token→read/readline retry expectations to require closed-file errors and unchanged operands.
- [ ] Run focused and full Go tests in a local checkout; not available through the remote GitHub editing workflow.
- [ ] Verify all related close/EOF behavior matrix tests.

Status: implementation and regression expectations committed to main; local Go test execution pending. CI ignored.
