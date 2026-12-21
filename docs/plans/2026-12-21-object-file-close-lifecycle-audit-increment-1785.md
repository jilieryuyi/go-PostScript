# Increment 1785 — File Close lifecycle and error-boundary audit

## Goal
Audit terminal Close behavior and avoid duplicating already comprehensive regression coverage.

## Findings
- Close flushes writable output before invoking the resource closer.
- Flush and underlying Close errors are both retained with errors.Join.
- Endpoint references and buffered wrapper state are cleared on both successful and failed Close.
- Repeated Close is a no-op, including after cleanup errors.
- Shared ReadWrite endpoints are flushed/closed once.
- Existing tests cover concurrent Close, in-flight Read/Write serialization, waiters behind Close, typed-nil optional closers, and no input drain during Close.

## Progress
- [x] Reviewed object/file.go Close and NewFile lifecycle implementation.
- [x] Mapped existing lifecycle tests in object/object_test.go.
- [x] Confirmed planned cases already have direct regression coverage; no redundant test or helper added.
- [x] Reprioritized next increment to missing VM-level ReadWrite flushfile retry coverage.

Status: audit complete; no implementation change required.
