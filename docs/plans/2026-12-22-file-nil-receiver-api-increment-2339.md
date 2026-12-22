# Increment 2339 — File nil-receiver API contract

## Goal
Audit and lock down the nil-receiver behavior of File's exported API so callers get documented safe defaults or errors rather than panics.

## Scope
- Review every exported File method for nil receiver handling.
- Add one grouped regression to object/object_test.go.
- Cover capability/state queries, metadata markers, and I/O/lifecycle operations.
- No new test file; no production change unless a real nil dereference is found.

## Acceptance
- [ ] Add a grouped nil-receiver API regression to object/object_test.go.
- [ ] Confirm all exported methods are covered or explicitly documented as not applicable.
- [ ] Run the focused test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally.
- [x] Ignore CI results and record local validation separately.

## Initial audit
- [x] Access, CanRead, CanWrite, IsClosed, CloseError, HasCloser, HasDeferredDataEOF, WasFlushedToEOF, DataEOFOrigin, HasPendingByte, and ConsumeReadLineErrorRecovery contain nil-safe branches.
- [x] MarkDataEOFOrigin, MarkEOFOrigin, and MarkReadLineErrorRecovery return without mutation on nil.
- [x] Read, BytesAvailable, UnreadByte, Write, WriteDiscardingUnread, Flush, and Close return errors or safe sentinel values on nil.
- [ ] Add consolidated test assertions.
- Status: audit complete; regression implementation pending.
