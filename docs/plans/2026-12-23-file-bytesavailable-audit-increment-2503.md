# Increment 2503 — File.BytesAvailable accounting audit

## Goal
Audit BytesAvailable's count semantics across wrapper pushback, deferred errors/EOF, reader Len/Buffered capabilities, shared endpoint writes, and concurrent operations.

## Checklist
- [x] Audit nil/closed/access guards and unknown-count sentinel semantics.
- [x] Audit pending pushback inclusion, including unknown underlying availability.
- [x] Audit deferred non-EOF error ordering: hide bytes behind the error until it is delivered, but count pushback first.
- [x] Audit deferred data+EOF, EOF after explicit observation, Flush-owned EOF, and token EOF-origin special handling.
- [x] Audit Len precedence (including zero), Buffered fallback only for negative Len, and negative fallback behavior.
- [x] Audit max-int conversion and saturating pushback addition on 32-bit/64-bit integer widths.
- [x] Audit shared endpoint partial writes, write errors, newly appended bytes, and EOF epoch reopening.
- [x] Cross-check lock serialization with UnreadByte, in-flight Read/Write, Flush, and Close.
- [x] Existing Object tests cover the reviewed accounting and synchronization cases; no demonstrated production defect or justified missing regression.
- [ ] Local Go runtime verification pending; connected GitHub repository interface does not provide a local Go shell. CI is ignored.

## Findings
BytesAvailable rejects nil, closed, and non-readable files. It returns -1 when the underlying count is unknown or when EOF has already been observed, while preserving known zero before EOF observation.

A queued wrapper pushback byte is included even when the underlying reader count is unknown. If a deferred non-EOF error is waiting, only pushback is reported; buffered bytes behind that error remain hidden until the error is delivered. Deferred data+EOF and Flush-owned EOF are distinguished, and operator-owned token EOF retains its special count semantics.

Len takes precedence whenever nonnegative, including zero. Buffered is consulted only when Len is negative. Negative results from both methods remain unknown. The int-to-int64 conversion is safe for supported Go int widths, and adding one for pushback saturates at MaxInt64.

Shared writes report newly appended bytes after a fresh EOF epoch, including partial committed writes accompanied by errors. Locking serializes the count query with Read, Write, Flush, Close, and UnreadByte so wrapper state and underlying Len/Buffered are observed consistently.

Existing tests cover these paths, including Len/Buffered precedence, zero and negative counts, max-int saturation, deferred error/EOF, pushback, shared partial writes, and synchronization. No demonstrated defect or grounded regression gap was identified; no source or test changes were made.

## Status
Static implementation/test audit complete. Runtime verification pending.
