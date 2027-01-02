# Increment 2170 — Token and EOF retry report verification

## Reported failures
- Both mixed token/read directions still report an expectation of `LiteralNameKind` for unquoted `x`.
- A read retry reports `file is closed after close error`.

## Current main inspection
- `vm/vm_test.go`: both mixed-order cases expect `object.NameKind` and `Executable=true`.
- `TestReadOperatorRecoversAfterEOFCloseError`: the first EOF operation asserts the host Close error and unchanged operands; the retry asserts successful stable EOF (`false`).
- `vm/operator.go`: `readStreamByteWithEOFPolicy` returns `io.EOF` immediately when `file.IsClosed()` is true.
- `object/file.go`: `Close` marks the File closed before returning a host Close error and releases the host endpoints. It does not retain a separate "closed after close error" state.

## Conclusion
The supplied failure output does not match the current main source inspected in this increment. The literal-name expectation and the quoted closed-after-error message are absent from the corresponding current-main implementation/test paths. Re-applying the same code changes would duplicate existing behavior and risk regressions.

## Progress
- [x] Inspect current main test expectations.
- [x] Inspect current main read/close lifecycle implementation.
- [x] Update development plan and log.
- [ ] Re-run the reported tests from a worktree synchronized to current main and capture its commit SHA/source lines.
- [ ] Continue fixing any failures reproducible against that exact revision.

**Status:** current main already contains the expected behavior; reported run appears to use a different source revision. No Go tests were executed in this increment. CI results are intentionally ignored.
